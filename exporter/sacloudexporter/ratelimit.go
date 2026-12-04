package sacloudexporter

import (
	"context"
	"time"

	"golang.org/x/sync/semaphore"
)

// rateLimitWindow is the window of the server side rate limits.
const rateLimitWindow = time.Second

// rateLimiter keeps the log lines and the requests sent to the logs endpoint
// within the per-window limits of SAKURA Cloud Monitoring Suite.
//
// How the server measures the rate is not documented and may change, so the
// limiter does not assume any particular algorithm. Lines and requests count
// against the limit from the moment a request is about to be sent until one
// window after its response is received. Whenever the server accounts for a
// request while it is in flight, no window of that length, fixed or sliding,
// can contain more than the limit. The price is a sustained throughput
// slightly below the limit.
type rateLimiter struct {
	lines    *semaphore.Weighted
	requests *semaphore.Weighted
	window   time.Duration
}

func newRateLimiter(maxLines, maxRequests int, window time.Duration) *rateLimiter {
	return &rateLimiter{
		lines:    semaphore.NewWeighted(int64(maxLines)),
		requests: semaphore.NewWeighted(int64(maxRequests)),
		window:   window,
	}
}

// acquire blocks until a request with the given number of lines may be sent.
// lines must not exceed the line limit. The returned function must be called
// once the request has completed, whether it succeeded or not.
func (l *rateLimiter) acquire(ctx context.Context, lines int) (func(), error) {
	if err := l.lines.Acquire(ctx, int64(lines)); err != nil {
		return nil, err
	}
	if err := l.requests.Acquire(ctx, 1); err != nil {
		l.lines.Release(int64(lines))
		return nil, err
	}
	return func() {
		time.AfterFunc(l.window, func() {
			l.requests.Release(1)
			l.lines.Release(int64(lines))
		})
	}, nil
}
