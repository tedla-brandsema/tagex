// Policy applies different worker limits to the same job definition.
package main

import (
	"fmt"

	"github.com/tedla-brandsema/tagex"
)

type limit struct{ ceiling int }

func (*limit) Name() string              { return "limit" }
func (*limit) Mode() tagex.DirectiveMode { return tagex.MutMode }
func (d *limit) Handle(n int) (int, error) {
	if n < 1 {
		return n, fmt.Errorf("workers must be positive")
	}
	return min(n, d.ceiling), nil
}

func policy(ceiling int) *tagex.Tag {
	tag := tagex.NewTag("plan")
	tagex.MustRegisterDirective(tag, &limit{ceiling: ceiling})
	return tag
}

type Job struct {
	Workers int `plan:"limit"`
	queued  bool
}

func (j *Job) Success() error {
	j.queued = true // Stand in for a queue operation.
	return nil
}

func main() {
	free, premium := policy(4), policy(16)
	for _, request := range []struct {
		plan    *tagex.Tag
		workers int
	}{{free, 12}, {premium, 12}, {free, 0}} {
		job := Job{Workers: request.workers}
		err := request.plan.ProcessStruct(&job)
		fmt.Printf("requested=%d workers=%d queued=%t error=%t\n", request.workers, job.Workers, job.queued, err != nil)
	}
}
