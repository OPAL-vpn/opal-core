package probe_test

import (
	"context"
	"errors"
	"fmt"
	"math"
	"slices"
	"testing"
	"time"

	"pgregory.net/rapid"

	"github.com/OPAL-vpn/opal-core/internal/domain/probe"
	"github.com/OPAL-vpn/opal-core/internal/domain/secret"
	"github.com/OPAL-vpn/opal-core/internal/domain/subscription"
)

const (
	target = "https://example.com/generate_204"
	ms     = time.Millisecond
	lost   = time.Duration(-1)
)

// network answers in place of a real one. For every profile it holds the time
// each request takes, in order; lost is a request that failed.
type network struct {
	answers  map[string][]time.Duration
	requests []probe.Request
}

func (n *network) Request(ctx context.Context, p subscription.Profile, r probe.Request) (time.Duration, error) {
	n.requests = append(n.requests, r)

	if err := ctx.Err(); err != nil {
		return 0, err
	}

	left := n.answers[p.Name()]
	if len(left) == 0 {
		return 0, errors.New("no answer")
	}
	n.answers[p.Name()] = left[1:]

	if left[0] == lost {
		return 0, errors.New("no answer")
	}

	return left[0], nil
}

// The pipeline from decision 0006.
func TestDefaultPipelineFromTheRecord(t *testing.T) {
	pipeline := probe.Pipeline{
		probe.HTTP(target, probe.Expect(204), probe.Timeout(3*time.Second)),
		probe.Repeat(3, probe.MaxLoss(0.34)),
		probe.Keep(1, probe.ByMedian),
	}
	net := &network{answers: map[string][]time.Duration{
		"slow": {90 * ms, 90 * ms, 90 * ms, 90 * ms},
		"fast": {300 * ms, 20 * ms, lost, 40 * ms},
		"dead": {lost},
	}}

	got, err := pipeline.Run(t.Context(), net, profiles(t, "slow", "fast", "dead"))
	if err != nil || !slices.Equal(names(got), []string{"fast"}) {
		t.Fatalf("got %v, error %v", names(got), err)
	}
	if median, ok := got[0].Median(); !ok || median != 30*ms {
		t.Errorf("the warm-up must not count: got median %v", median)
	}
}

func TestHTTP(t *testing.T) {
	net := &network{answers: map[string][]time.Duration{"alive": {5 * ms}, "dead": {lost}}}

	got := run(t, net, probe.Pipeline{probe.HTTP(target)}, "dead", "alive")
	if !slices.Equal(names(got), []string{"alive"}) {
		t.Errorf("got %v, want only the profile that answered", names(got))
	}

	usual := probe.Request{URL: target, Expect: 204, Timeout: 3 * time.Second}
	if !slices.Equal(net.requests, []probe.Request{usual, usual}) {
		t.Errorf("got requests %+v, want one per profile: %+v", net.requests, usual)
	}

	net = &network{answers: map[string][]time.Duration{"alive": {5 * ms, 5 * ms}}}
	run(t, net, probe.Pipeline{
		probe.HTTP(target, probe.Expect(200), probe.Timeout(time.Second)),
		probe.Repeat(1),
	}, "alive")

	custom := probe.Request{URL: target, Expect: 200, Timeout: time.Second}
	if !slices.Equal(net.requests, []probe.Request{custom, custom}) {
		t.Errorf("got requests %+v, want the same one repeated: %+v", net.requests, custom)
	}
}

func TestRepeat(t *testing.T) {
	const warmUp = ms

	for name, c := range map[string]struct {
		answers  []time.Duration
		repeat   probe.Step
		survives bool
		loss     float64
	}{
		"no loss":                    {[]time.Duration{warmUp, ms, ms}, probe.Repeat(2), true, 0},
		"any loss is too much":       {[]time.Duration{warmUp, ms, lost}, probe.Repeat(2), false, 0},
		"loss right at the limit":    {[]time.Duration{warmUp, ms, lost}, probe.Repeat(2, probe.MaxLoss(0.5)), true, 0.5},
		"loss above the limit":       {[]time.Duration{warmUp, ms, lost, lost}, probe.Repeat(3, probe.MaxLoss(0.5)), false, 0},
		"everything lost, tolerated": {[]time.Duration{warmUp, lost}, probe.Repeat(1, probe.MaxLoss(1)), true, 1},
	} {
		net := &network{answers: map[string][]time.Duration{"p": c.answers}}

		got := run(t, net, probe.Pipeline{probe.HTTP(target), c.repeat}, "p")
		if (len(got) == 1) != c.survives {
			t.Errorf("%s: got %v", name, names(got))
		}
		if len(got) == 1 && got[0].Loss() != c.loss {
			t.Errorf("%s: got loss %v, want %v", name, got[0].Loss(), c.loss)
		}
	}
}

func TestRepeatNeedsARequest(t *testing.T) {
	_, err := probe.Pipeline{probe.Repeat(1)}.Run(t.Context(), &network{}, profiles(t, "p"))
	if !errors.Is(err, probe.ErrNoRequest) {
		t.Errorf("got %v, want %v", err, probe.ErrNoRequest)
	}
}

func TestKeep(t *testing.T) {
	answers := func() *network {
		return &network{answers: map[string][]time.Duration{
			"silent":     {ms, lost, lost},
			"slow":       {ms, 50 * ms, 50 * ms},
			"fast lossy": {ms, 10 * ms, lost},
			"fast":       {ms, 10 * ms, 10 * ms},
			"fast too":   {ms, 10 * ms, 10 * ms},
		}}
	}
	order := []string{"fast", "fast too", "fast lossy", "slow", "silent"}

	for _, n := range []int{1, 3, 5, 100} {
		got := run(t, answers(), probe.Pipeline{
			probe.HTTP(target), probe.Repeat(2, probe.MaxLoss(1)), probe.Keep(n, probe.ByMedian),
		}, "silent", "slow", "fast lossy", "fast", "fast too")

		if want := order[:min(n, len(order))]; !slices.Equal(names(got), want) {
			t.Errorf("keep %d: got %v, want %v", n, names(got), want)
		}
	}
}

func TestMedian(t *testing.T) {
	for _, c := range []struct {
		answers []time.Duration
		want    time.Duration
	}{
		{[]time.Duration{7 * ms}, 7 * ms},
		{[]time.Duration{9 * ms, 4 * ms}, 6500 * time.Microsecond},
		{[]time.Duration{90 * ms, 1 * ms, 5 * ms}, 5 * ms},
	} {
		net := &network{answers: map[string][]time.Duration{"p": append([]time.Duration{ms}, c.answers...)}}

		got := run(t, net, probe.Pipeline{probe.HTTP(target), probe.Repeat(len(c.answers))}, "p")
		if median, ok := got[0].Median(); !ok || median != c.want {
			t.Errorf("%v: got %v, %v; want %v", c.answers, median, ok, c.want)
		}
	}

	if median, ok := (probe.Candidate{}).Median(); ok || median != 0 {
		t.Errorf("no measurements: got %v, %v", median, ok)
	}
}

// If the user presses Ctrl+C, the profiles are not to blame.
func TestCancelIsNotFailure(t *testing.T) {
	for name, pipeline := range map[string]probe.Pipeline{
		"while trying":    {probe.HTTP(target)},
		"while repeating": {probe.HTTP(target), probe.Repeat(5, probe.MaxLoss(1))},
	} {
		ctx, cancel := context.WithCancel(t.Context())
		net := &cancelling{after: 2, cancel: cancel}

		got, err := pipeline.Run(ctx, net, profiles(t, "one", "two", "three"))
		if !errors.Is(err, context.Canceled) || got != nil {
			t.Errorf("%s: got %v, error %v", name, names(got), err)
		}
		if net.deaf {
			t.Errorf("%s: a request in flight was not told about the cancellation", name)
		}
		if net.made != 2 {
			t.Errorf("%s: %d requests were made, want none after the cancellation", name, net.made)
		}
	}
}

// cancelling answers every request and cancels the context during one of them.
type cancelling struct {
	made, after int
	cancel      func()
	// deaf means that a request did not see the cancellation.
	deaf bool
}

func (c *cancelling) Request(ctx context.Context, _ subscription.Profile, _ probe.Request) (time.Duration, error) {
	c.made++
	if c.made == c.after {
		c.cancel()
		c.deaf = ctx.Err() == nil
	}

	return ms, nil
}

func TestImpossibleStepsPanic(t *testing.T) {
	for name, build := range map[string]func(){
		"no URL":           func() { probe.HTTP("") },
		"not a URL":        func() { probe.HTTP("example.com") },
		"no such status":   func() { probe.HTTP(target, probe.Expect(0)) },
		"no time":          func() { probe.HTTP(target, probe.Timeout(0)) },
		"repeat nothing":   func() { probe.Repeat(0) },
		"loss in percent":  func() { probe.Repeat(3, probe.MaxLoss(34)) },
		"negative loss":    func() { probe.Repeat(3, probe.MaxLoss(-0.1)) },
		"keep nothing":     func() { probe.Keep(0, probe.ByMedian) },
		"keep in no order": func() { probe.Keep(1, nil) },
	} {
		func() {
			defer func() {
				if recover() == nil {
					t.Errorf("%s: must panic when the pipeline is built", name)
				}
			}()
			build()
		}()
	}
}

// A step may run on its own, so it must leave the list of the caller alone.
func TestStepsLeaveTheirInputAlone(t *testing.T) {
	net := &network{answers: map[string][]time.Duration{"slow": {9 * ms}, "fast": {ms}}}
	in := run(t, net, probe.Pipeline{probe.HTTP(target)}, "slow", "fast")

	if _, err := probe.Keep(2, probe.ByMedian).Run(t.Context(), net, in); err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(names(in), []string{"slow", "fast"}) {
		t.Errorf("Keep sorted the list it was given: %v", names(in))
	}
}

func TestStepsLeaveEarlierMeasurementsAlone(t *testing.T) {
	net := &network{answers: map[string][]time.Duration{"p": {ms, 5 * ms, 5 * ms, 80 * ms, 80 * ms}}}
	in := run(t, net, probe.Pipeline{probe.HTTP(target), probe.Repeat(2)}, "p")

	if _, err := probe.Repeat(2).Run(t.Context(), net, in); err != nil {
		t.Fatal(err)
	}
	if median, _ := in[0].Median(); median != 5*ms {
		t.Errorf("a later step changed the median from 5ms to %v", median)
	}
}

func TestKeepLeavesEqualCandidatesInOrder(t *testing.T) {
	net := &network{answers: map[string][]time.Duration{}}

	var given, fast, slow []string
	for i := range 40 {
		name := fmt.Sprintf("profile %d", i)
		given = append(given, name)

		if i%3 == 0 {
			net.answers[name], fast = []time.Duration{ms}, append(fast, name)
		} else {
			net.answers[name], slow = []time.Duration{9 * ms}, append(slow, name)
		}
	}

	got := run(t, net, probe.Pipeline{probe.HTTP(target), probe.Keep(40, probe.ByMedian)}, given...)
	if want := slices.Concat(fast, slow); !slices.Equal(names(got), want) {
		t.Errorf("equal candidates changed places: %v", names(got))
	}
}

func TestPipelineNeverInvents(t *testing.T) {
	all := profiles(t, "a", "b", "c", "d", "e")

	rapid.Check(t, func(t *rapid.T) {
		given := all[:rapid.IntRange(0, len(all)).Draw(t, "profiles")]
		before := slices.Clone(given)
		pipeline, limit := drawPipeline(t)

		got, err := pipeline.Run(context.Background(), drawNetwork(t, given), given)
		if err != nil {
			t.Fatal(err)
		}
		if !slices.Equal(given, before) {
			t.Fatal("the pipeline changed the list it was given")
		}
		if len(got) > limit {
			t.Fatalf("%d candidates are left, want at most %d", len(got), limit)
		}

		seen := map[string]bool{}
		for _, c := range got {
			name := c.Profile().Name()
			if !slices.Contains(given, c.Profile()) || seen[name] {
				t.Fatalf("%q was not given or came out twice", name)
			}
			seen[name] = true

			if c.Loss() < 0 || c.Loss() > 1 {
				t.Fatalf("loss %v is out of range", c.Loss())
			}
		}
	})
}

// drawPipeline returns a random pipeline and the most candidates it may leave.
func drawPipeline(t *rapid.T) (probe.Pipeline, int) {
	pipeline, limit := probe.Pipeline{probe.HTTP(target)}, math.MaxInt

	for range rapid.IntRange(0, 4).Draw(t, "steps") {
		n := rapid.IntRange(1, 4).Draw(t, "n")

		switch rapid.SampledFrom([]string{"http", "repeat", "keep"}).Draw(t, "step") {
		case "http":
			pipeline = append(pipeline, probe.HTTP(target))
		case "repeat":
			loss := rapid.Float64Range(0, 1).Draw(t, "loss")
			pipeline = append(pipeline, probe.Repeat(n, probe.MaxLoss(loss)))
		case "keep":
			pipeline = append(pipeline, probe.Keep(n, probe.ByMedian))
			limit = min(limit, n)
		}
	}

	return pipeline, limit
}

func drawNetwork(t *rapid.T, given []subscription.Profile) *network {
	answer := rapid.SampledFrom([]time.Duration{lost, ms, 2 * ms, 9 * ms})
	net := &network{answers: map[string][]time.Duration{}}

	for _, p := range given {
		net.answers[p.Name()] = rapid.SliceOfN(answer, 0, 12).Draw(t, p.Name())
	}

	return net
}

func run(t *testing.T, net probe.Requester, p probe.Pipeline, names ...string) []probe.Candidate {
	t.Helper()

	got, err := p.Run(t.Context(), net, profiles(t, names...))
	if err != nil {
		t.Fatal(err)
	}

	return got
}

func profiles(t *testing.T, names ...string) []subscription.Profile {
	t.Helper()

	all := make([]subscription.Profile, 0, len(names))
	for _, name := range names {
		p, err := subscription.NewProfile(name, subscription.XrayJSON, secret.New("data"))
		if err != nil {
			t.Fatal(err)
		}
		all = append(all, p)
	}

	return all
}

func names(candidates []probe.Candidate) []string {
	all := make([]string, 0, len(candidates))
	for _, c := range candidates {
		all = append(all, c.Profile().Name())
	}

	return all
}
