package fsm

import (
	"reflect"
	"slices"
)

// Edge describes a registered transition type edge (From + Event -> To).
type Edge struct {
	From  reflect.Type
	Event reflect.Type
	To    reflect.Type
}

// Graph exposes a state machine's static transition edges for verification or export.
type Graph interface {
	Edges() []Edge
}

// GraphVisitor receives graph traversal callbacks when inspecting or rendering a Graph.
type GraphVisitor interface {
	Begin(g Graph) error
	VisitEdge(e Edge) error
	End() error
}

// Accept traverses g's edges using v, stopping on the first error.
func Accept(g Graph, v GraphVisitor) error {
	if err := v.Begin(g); err != nil {
		return err
	}
	for _, e := range g.Edges() {
		if err := v.VisitEdge(e); err != nil {
			return err
		}
	}
	return v.End()
}

// Spec wraps a Flow and records transition type edges for compile-time/test
// graph verification, reachability analysis, and diagram generation.
// Runtime-only callers can use Flow directly without touching reflection.
type Spec[State, Event, System any] struct {
	Flow  *Flow[State, Event, System]
	edges []Edge
}

// NewSpec creates a Spec backed by f (or a new Flow when f is nil).
func NewSpec[State, Event, System any](f *Flow[State, Event, System]) *Spec[State, Event, System] {
	if f == nil {
		f = &Flow[State, Event, System]{}
	}
	return &Spec[State, Event, System]{Flow: f}
}

// Register appends fn to sp.Flow and records its transition edge(s).
// Pass explicit target types when To is an interface covering multiple concrete states.
func Register[S, E, From, Event, To, System any](
	sp *Spec[S, E, System],
	fn Transition[From, Event, To, System],
	targets ...reflect.Type,
) {
	Append(sp.Flow, fn)

	fromType := reflect.TypeFor[From]()
	eventType := reflect.TypeFor[Event]()

	if len(targets) == 0 {
		sp.edges = append(sp.edges, Edge{
			From:  fromType,
			Event: eventType,
			To:    reflect.TypeFor[To](),
		})
		return
	}

	for _, to := range targets {
		sp.edges = append(sp.edges, Edge{
			From:  fromType,
			Event: eventType,
			To:    to,
		})
	}
}

// Edges returns a copy of all registered transition edges.
func (sp *Spec[State, Event, System]) Edges() []Edge {
	return slices.Clone(sp.edges)
}

// Accept traverses the registered transition graph using v.
func (sp *Spec[State, Event, System]) Accept(v GraphVisitor) error {
	return Accept(sp, v)
}

// Reachable returns all state types reachable from root via BFS in discovery order.
func (sp *Spec[State, Event, System]) Reachable(root reflect.Type) []reflect.Type {
	if root == nil {
		return nil
	}

	adj := make(map[reflect.Type][]reflect.Type)
	for _, e := range sp.edges {
		adj[e.From] = append(adj[e.From], e.To)
	}

	seen := map[reflect.Type]bool{root: true}
	queue := []reflect.Type{root}
	var out []reflect.Type

	for len(queue) > 0 {
		curr := queue[0]
		queue = queue[1:]
		out = append(out, curr)

		for _, next := range adj[curr] {
			if seen[next] {
				continue
			}
			seen[next] = true
			queue = append(queue, next)
		}
	}
	return out
}

// Terminals returns all target state types that have no outgoing edges.
func (sp *Spec[State, Event, System]) Terminals() []reflect.Type {
	hasOutgoing := make(map[reflect.Type]bool, len(sp.edges))
	for _, e := range sp.edges {
		hasOutgoing[e.From] = true
	}

	seen := make(map[reflect.Type]bool)
	var out []reflect.Type
	for _, e := range sp.edges {
		if hasOutgoing[e.To] || seen[e.To] {
			continue
		}
		seen[e.To] = true
		out = append(out, e.To)
	}
	return out
}

func typeName(t reflect.Type) string {
	if t == nil {
		return "<nil>"
	}
	if name := t.Name(); name != "" {
		return name
	}
	return t.String()
}
