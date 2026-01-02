package distjob

import (
	"context"
	"math/rand"
	"time"
)

type Runner struct {
	lock    DistributedLock
	options Options
}

func New(lock DistributedLock, opts Options) *Runner {
	return &Runner{
		lock:    lock,
		options: opts,
	}
}

func (r *Runner) Start(job Job) {
	go func() {
		ticker := time.NewTicker(r.options.Interval)
		defer ticker.Stop()

		for {
			<-ticker.C

			if r.options.Jitter > 0 {
				time.Sleep(time.Duration(rand.Int63n(int64(r.options.Jitter))))
			}

			locked, err := r.lock.TryLock(job.Name())
			if err != nil || !locked {
				continue
			}

			ctx, cancel := context.WithTimeout(
				context.Background(),
				r.options.Timeout,
			)

			_ = job.Run(ctx)

			cancel()
			_ = r.lock.Unlock(job.Name())
		}
	}()
}
