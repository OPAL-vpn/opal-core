// Package probe finds out which profiles work and which of them is best. A
// pipeline is a list of steps; each step makes requests through the profiles or
// sorts them, and passes on the ones that stay.
//
// A request that fails is a measurement, not an error: it counts as lost, and
// the pipeline goes on.
package probe

import (
	"context"
	"time"

	"github.com/OPAL-vpn/opal-core/internal/domain/subscription"
)

// Request is an HTTP GET made through a profile.
type Request struct {
	URL string
	// Expect is the status code that counts as a success.
	Expect int
	// Timeout is how long the request may take.
	Timeout time.Duration
}

// Requester makes requests through profiles, connected or not. The domain does
// not touch the network, so an adapter provides this.
//
// If a profile needs something running first, such as an engine, keep it running
// between requests: Repeat counts on the first request alone paying for the
// start. Whoever created the Requester closes it after the pipeline.
type Requester interface {
	// Request makes one request and returns how long it took. Any error means
	// that the request is lost; so do another status code and a timeout.
	Request(ctx context.Context, p subscription.Profile, r Request) (time.Duration, error)
}

// Pipeline is a list of steps, run in order. Build it in Go:
//
//	probe.Pipeline{
//		probe.HTTP("https://example.com/generate_204"),
//		probe.Repeat(3, probe.MaxLoss(0.34)),
//		probe.Keep(1, probe.ByMedian),
//	}
type Pipeline []Step

// Run passes the profiles through the steps and returns those that are left. A
// step gets all profiles left by the step before it and tries them one after
// another. An empty result without an error means that no profile
// passed. Run stops with an error and no candidates only if ctx is cancelled or
// if Repeat comes before HTTP (ErrNoRequest).
func (p Pipeline) Run(ctx context.Context, net Requester, profiles []subscription.Profile) ([]Candidate, error) {
	candidates := make([]Candidate, 0, len(profiles))
	for _, profile := range profiles {
		candidates = append(candidates, Candidate{profile: profile})
	}

	for _, step := range p {
		left, err := step.Run(ctx, net, candidates)
		if err != nil {
			return nil, err
		}

		candidates = left
	}

	return candidates, nil
}
