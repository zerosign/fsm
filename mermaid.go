package fsm

import (
	"fmt"
	"io"
	"strings"
)

// MermaidVisitor renders a Graph as a Mermaid stateDiagram-v2.
// When Out is nil, output is buffered internally and returned by String().
type MermaidVisitor struct {
	Out io.Writer
	buf strings.Builder
}

// NewMermaidVisitor creates a MermaidVisitor writing to out (or buffering when nil).
func NewMermaidVisitor(out io.Writer) *MermaidVisitor {
	return &MermaidVisitor{Out: out}
}

func (m *MermaidVisitor) writer() io.Writer {
	if m.Out != nil {
		return m.Out
	}
	return &m.buf
}

// Begin writes the Mermaid stateDiagram-v2 header.
func (m *MermaidVisitor) Begin(_ Graph) error {
	if m.Out == nil {
		m.buf.Reset()
	}
	_, err := fmt.Fprintln(m.writer(), "stateDiagram-v2")
	return err
}

// VisitEdge writes a single state transition line in Mermaid syntax.
func (m *MermaidVisitor) VisitEdge(e Edge) error {
	_, err := fmt.Fprintf(m.writer(), "    %s --> %s : %s\n", typeName(e.From), typeName(e.To), typeName(e.Event))
	return err
}

// End completes the Mermaid diagram traversal.
func (m *MermaidVisitor) End() error {
	return nil
}

// String returns the buffered Mermaid output (empty when Out is set).
func (m *MermaidVisitor) String() string {
	return m.buf.String()
}

// Mermaid renders the registered transition graph as a Mermaid stateDiagram-v2.
func (sp *Spec[State, Event, System]) Mermaid() string {
	var v MermaidVisitor
	_ = sp.Accept(&v)
	return v.String()
}
