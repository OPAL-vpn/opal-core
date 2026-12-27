package probe

import (
	"context"
	"slices"
	"strings"
	"time"

	"github.com/OPAL-vpn/opal-core/internal/domain/fault"
)

// ErrNoRequest means that Repeat comes before HTTP in a pipeline: there is
// nothing to repeat yet.
const ErrNoRequest = fault.Code("probe-without-request")

// Step takes the candidates that are still in the running and returns those
// that stay. It does not change the slice it was given. Impossible settings, such
// as zero repeats or a status code of 0, are a mistake in the program: building
// such a step panics.
type Step interface {
	Run(ctx context.Context, net Requester, in []Candidate) ([]Candidate, error)
}

// HTTP makes one request through every profile and drops the profiles where it
// failed. By default it expects status 204 within 3 seconds.
func HTTP(url string, options ...HTTPOption) Step {
	r := Request{URL: url, Expect: 204, Timeout: 3 * time.Second}
	for _, set := range options {
		set(&r)
	}

	must(strings.HasPrefix(url, "http://") || strings.HasPrefix(url, "https://"), "HTTP needs a URL with http:// or https://")
	must(r.Expect >= 100 && r.Expect <= 599, "HTTP needs a status code from 100 to 599")
	must(r.Timeout > 0, "HTTP needs time to wait for an answer")

	return httpStep{request: r}
}

// HTTPOption changes a setting of HTTP.
type HTTPOption func(*Request)

// Expect sets the status code that counts as a success.
func Expect(status int) HTTPOption { return func(r *Request) { r.Expect = status } }

// Timeout sets how long one request may take.
func Timeout(d time.Duration) HTTPOption { return func(r *Request) { r.Timeout = d } }

type httpStep struct{ request Request }

func (s httpStep) Run(ctx context.Context, net Requester, in []Candidate) ([]Candidate, error) {
	return filter(in, func(c Candidate) (Candidate, bool, error) {
		c.request = s.request
		c, err := measure(ctx, net, c, 1)

		return c, c.Loss() == 0, err
	})
}

// Repeat makes the request of the HTTP step before it, with the same settings, n
// more times through every profile, and drops the profiles that lose more than
// MaxLoss. Loss and Median then speak of these n requests only: the first one
// also paid for setting the connection up. By default no loss is allowed.
func Repeat(n int, options ...RepeatOption) Step {
	s := repeatStep{times: n}
	for _, set := range options {
		set(&s)
	}

	must(n > 0, "Repeat needs at least one request")
	must(s.maxLoss >= 0 && s.maxLoss <= 1, "MaxLoss is a share from 0 to 1")

	return s
}

// RepeatOption changes a setting of Repeat.
type RepeatOption func(*repeatStep)

// MaxLoss sets the share of lost requests, from 0 to 1, that a profile may have
// and still stay. Exactly this share is still allowed.
func MaxLoss(share float64) RepeatOption { return func(s *repeatStep) { s.maxLoss = share } }

type repeatStep struct {
	times   int
	maxLoss float64
}

func (s repeatStep) Run(ctx context.Context, net Requester, in []Candidate) ([]Candidate, error) {
	return filter(in, func(c Candidate) (Candidate, bool, error) {
		if c.request == (Request{}) {
			return c, false, ErrNoRequest
		}

		c, err := measure(ctx, net, c, s.times)

		return c, c.Loss() <= s.maxLoss, err
	})
}

// Keep sorts the candidates and leaves the first n. Equal candidates stay in
// the order the server gave them.
func Keep(n int, order Order) Step {
	must(n > 0, "Keep needs room for at least one candidate")
	must(order != nil, "Keep needs an order")

	return keepStep{count: n, order: order}
}

type keepStep struct {
	count int
	order Order
}

func (s keepStep) Run(_ context.Context, _ Requester, in []Candidate) ([]Candidate, error) {
	sorted := slices.Clone(in)
	slices.SortStableFunc(sorted, s.order)

	return sorted[:min(s.count, len(sorted))], nil
}

// filter builds a new list of the candidates that judge lets through.
func filter(in []Candidate, judge func(Candidate) (Candidate, bool, error)) ([]Candidate, error) {
	out := make([]Candidate, 0, len(in))

	for _, c := range in {
		judged, stays, err := judge(c)
		if err != nil {
			return nil, err
		}

		if stays {
			out = append(out, judged)
		}
	}

	return out, nil
}

// measure makes the candidate's request n times in place of its earlier
// measurements. The only error it returns is a cancelled context: a failed
// request is a measurement, not an error.
func measure(ctx context.Context, net Requester, c Candidate, n int) (Candidate, error) {
	c.sent, c.times = n, nil

	for range n {
		took, err := net.Request(ctx, c.profile, c.request)
		if ctx.Err() != nil {
			return c, ctx.Err()
		}

		if err == nil {
			c.times = append(c.times, took)
		}
	}

	return c, nil
}

func must(ok bool, rule string) {
	if !ok {
		panic("probe: " + rule)
	}
}
