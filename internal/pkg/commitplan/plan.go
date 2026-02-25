// Package commitplan provides a lightweight transaction management abstraction.
// A Plan holds a list of Mutations to be applied atomically to the database.
// The plan itself is database-agnostic; drivers (e.g. the Spanner driver) are
// responsible for translating Mutations and applying them.
package commitplan

// Mutation is any operation that can be applied to the database.
// Concrete types (e.g. *spanner.Mutation) are wrapped behind this interface so
// that the application layer stays free of infrastructure dependencies.
type Mutation interface{}

// Plan holds a list of mutations to be applied atomically.
type Plan struct {
	mutations []Mutation
}

// NewPlan creates an empty Plan.
func NewPlan() *Plan { return &Plan{} }

// Add appends a mutation to the plan. Nil mutations are silently ignored so
// that callers can pass conditional mutations without extra nil-checks.
func (p *Plan) Add(mut Mutation) {
	if mut == nil {
		return
	}
	p.mutations = append(p.mutations, mut)
}

// Mutations returns the slice of mutations in insertion order.
func (p *Plan) Mutations() []Mutation { return p.mutations }

// IsEmpty reports whether the plan contains no mutations.
func (p *Plan) IsEmpty() bool { return len(p.mutations) == 0 }
