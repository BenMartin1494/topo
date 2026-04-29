package workflows

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/arm/topo/internal/output/term"
	"github.com/arm/topo/internal/workflows"
)

// Detail renders a single workflow with its full step list.
type Detail workflows.Workflow

func (d Detail) AsJSON() (string, error) {
	// Round-trip via the underlying workflow type so the JSON shape matches
	// the one used by Collection — clients can rely on a single schema.
	b, err := json.MarshalIndent(workflows.Workflow(d), "", "  ")
	if err != nil {
		return "", err
	}
	return string(b), nil
}

func (d Detail) AsPlain(isTTY bool) (string, error) {
	cyan := func(s string) string { return s }
	yellow := func(s string) string { return s }
	if isTTY {
		cyan = func(s string) string { return term.Color(term.Cyan, s) }
		yellow = func(s string) string { return term.Color(term.Yellow, s) }
	}

	var b strings.Builder

	fmt.Fprintf(&b, "%s — %s\n\n", cyan(d.Name), d.Title)
	fmt.Fprintf(&b, "When: %s\n\n", d.When)
	b.WriteString("Steps:\n")

	for _, step := range d.Steps {
		fmt.Fprintf(&b, "\n  %s\n", yellow(step.Command))
		b.WriteString(term.WrapText(step.Description, 80, 2))
		b.WriteString("\n")
	}

	if len(d.SeeAlso) > 0 {
		fmt.Fprintf(&b, "\nSee also: %s\n", strings.Join(d.SeeAlso, ", "))
	}

	return b.String(), nil
}
