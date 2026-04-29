package workflows

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/arm/topo/internal/output/term"
	"github.com/arm/topo/internal/workflows"
)

// Collection renders the catalogue of workflows in summary form.
type Collection []workflows.Workflow

func (c Collection) AsJSON() (string, error) {
	b, err := json.MarshalIndent(c, "", "  ")
	if err != nil {
		return "", err
	}
	return string(b), nil
}

func (c Collection) AsPlain(isTTY bool) (string, error) {
	cyan := func(s string) string { return s }
	if isTTY {
		cyan = func(s string) string { return term.Color(term.Cyan, s) }
	}

	var b strings.Builder

	for i, w := range c {
		if i > 0 {
			b.WriteString("\n")
		}
		fmt.Fprintf(&b, "%s — %s\n", cyan(w.Name), w.Title)
		fmt.Fprintf(&b, "  When: %s\n", w.When)
	}

	if len(c) > 0 {
		b.WriteString("\nShow a workflow's steps with: topo workflows show <name>\n")
	}

	return b.String(), nil
}
