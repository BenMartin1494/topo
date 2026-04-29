package workflows_test

import (
	"bytes"
	"encoding/json"
	"testing"

	"github.com/arm/topo/internal/output/printable"
	"github.com/arm/topo/internal/output/term"
	outputworkflows "github.com/arm/topo/internal/output/workflows"
	"github.com/arm/topo/internal/workflows"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestPrintWorkflowCollection(t *testing.T) {
	t.Run("plain output lists name title and when for each workflow", func(t *testing.T) {
		c := outputworkflows.Collection{
			{
				Name:  "try-example",
				Title: "Try topo with a ready-made example",
				When:  "You want the shortest path to a running deployment",
			},
			{
				Name:  "dev-loop",
				Title: "Iterate on a single service",
				When:  "You are actively developing one service",
			},
		}

		var outBuf bytes.Buffer

		err := printable.Print(c, &outBuf, term.Plain)

		require.NoError(t, err)
		want := `try-example — Try topo with a ready-made example
  When: You want the shortest path to a running deployment

dev-loop — Iterate on a single service
  When: You are actively developing one service

Show a workflow's steps with: topo workflows show <name>
`
		assert.Equal(t, want, outBuf.String())
	})

	t.Run("json output is an array of workflows", func(t *testing.T) {
		c := outputworkflows.Collection{
			{
				Name:  "try-example",
				Title: "Try topo with a ready-made example",
				When:  "You want the shortest path to a running deployment",
				Steps: []workflows.Step{
					{Command: "topo clone hello-world", Description: "Clone an example"},
				},
			},
		}

		var outBuf bytes.Buffer

		err := printable.Print(c, &outBuf, term.JSON)

		require.NoError(t, err)
		var got []map[string]any
		require.NoError(t, json.Unmarshal(outBuf.Bytes(), &got))
		want := []map[string]any{
			{
				"name":  "try-example",
				"title": "Try topo with a ready-made example",
				"when":  "You want the shortest path to a running deployment",
				"steps": []any{
					map[string]any{
						"command":     "topo clone hello-world",
						"description": "Clone an example",
					},
				},
			},
		}
		assert.Equal(t, want, got)
	})
}

func TestPrintWorkflowDetail(t *testing.T) {
	t.Run("plain output lists each step with command and description", func(t *testing.T) {
		d := outputworkflows.Detail{
			Name:  "try-example",
			Title: "Try topo with a ready-made example",
			When:  "You want the shortest path to a running deployment",
			Steps: []workflows.Step{
				{
					Command:     "topo clone hello-world",
					Description: "Clone an example project into the current directory",
				},
				{
					Command:     "topo deploy --target user@host",
					Description: "Build, transfer, and start the project's services on the target host",
				},
			},
			SeeAlso: []string{"host-setup", "dev-loop"},
		}

		var outBuf bytes.Buffer

		err := printable.Print(d, &outBuf, term.Plain)

		require.NoError(t, err)
		out := outBuf.String()
		assert.Contains(t, out, "try-example — Try topo with a ready-made example")
		assert.Contains(t, out, "When: You want the shortest path to a running deployment")
		assert.Contains(t, out, "topo clone hello-world")
		assert.Contains(t, out, "Clone an example project into the current directory")
		assert.Contains(t, out, "topo deploy --target user@host")
		assert.Contains(t, out, "See also: host-setup, dev-loop")
	})

	t.Run("json output uses the same shape as a workflow entry", func(t *testing.T) {
		d := outputworkflows.Detail{
			Name:  "dev-loop",
			Title: "Iterate on a single service",
			When:  "You are actively developing one service",
			Steps: []workflows.Step{
				{Command: "topo run --service x", Description: "Run the service"},
			},
		}

		var outBuf bytes.Buffer

		err := printable.Print(d, &outBuf, term.JSON)

		require.NoError(t, err)
		var got map[string]any
		require.NoError(t, json.Unmarshal(outBuf.Bytes(), &got))
		want := map[string]any{
			"name":  "dev-loop",
			"title": "Iterate on a single service",
			"when":  "You are actively developing one service",
			"steps": []any{
				map[string]any{
					"command":     "topo run --service x",
					"description": "Run the service",
				},
			},
		}
		assert.Equal(t, want, got)
	})
}
