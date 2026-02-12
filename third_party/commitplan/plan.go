package commitplan

import "cloud.google.com/go/spanner"

type Plan struct {
	mutations []*spanner.Mutation
}

func NewPlan() *Plan {
	return &Plan{mutations: make([]*spanner.Mutation, 0, 4)}
}

func (p *Plan) Add(mutation *spanner.Mutation) {
	if mutation == nil {
		return
	}
	p.mutations = append(p.mutations, mutation)
}

func (p *Plan) Mutations() []*spanner.Mutation {
	if p == nil {
		return nil
	}
	return p.mutations
}
