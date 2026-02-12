package committer

import (
	"context"

	"cloud.google.com/go/spanner"
	"github.com/Vektor-AI/commitplan"
	spannerdriver "github.com/Vektor-AI/commitplan/drivers/spanner"
)

type Plan struct {
	inner *commitplan.Plan
}

func NewPlan() *Plan {
	return &Plan{inner: commitplan.NewPlan()}
}

func (p *Plan) Add(mutation *spanner.Mutation) {
	if p == nil || mutation == nil {
		return
	}
	p.inner.Add(mutation)
}

type Committer interface {
	Apply(ctx context.Context, plan *Plan) error
}

type SpannerCommitter struct {
	inner *spannerdriver.Committer
}

func NewSpannerCommitter(client *spanner.Client) *SpannerCommitter {
	return &SpannerCommitter{inner: spannerdriver.NewCommitter(client)}
}

func (c *SpannerCommitter) Apply(ctx context.Context, plan *Plan) error {
	if plan == nil {
		return nil
	}
	return c.inner.Apply(ctx, plan.inner)
}
