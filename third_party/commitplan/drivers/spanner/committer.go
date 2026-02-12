package spanner

import (
	"context"

	gospanner "cloud.google.com/go/spanner"
	"github.com/Vektor-AI/commitplan"
)

type Committer struct {
	client *gospanner.Client
}

func NewCommitter(client *gospanner.Client) *Committer {
	return &Committer{client: client}
}

func (c *Committer) Apply(ctx context.Context, plan *commitplan.Plan) error {
	if plan == nil || len(plan.Mutations()) == 0 {
		return nil
	}

	_, err := c.client.Apply(ctx, plan.Mutations())
	return err
}
