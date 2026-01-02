package distjob

import "time"

type Options struct {
	Interval time.Duration
	Timeout  time.Duration
	Jitter   time.Duration
}

func DefaultOptions(interval time.Duration) Options {
	return Options{
		Interval: interval,
		Timeout:  interval,
		Jitter:   0,
	}
}
