package distjob

import "context"

type Job interface {
	Name() string
	Run(ctx context.Context) error
}

type JobFunc struct {
	JobName string
	Handler func(ctx context.Context) error
}

func (j JobFunc) Name() string { return j.JobName }
func (j JobFunc) Run(ctx context.Context) error {
	return j.Handler(ctx)
}
