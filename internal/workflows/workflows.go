// Package workflows defines common end-to-end usage patterns for the topo CLI.
//
// Workflows are intentionally static, declarative data: they describe the
// shape of a sequence of topo commands a user would run to accomplish a
// specific goal (e.g. "try an example", "set up a new host"). They are
// rendered to humans and to LLM-facing tooling via the workflows command.
//
// Adding a new workflow is a single-file change: append to All.
package workflows

// Step is a single command-line step within a workflow.
type Step struct {
	// Command is the literal command a user would type, including any
	// example arguments. Rendered verbatim.
	Command string `json:"command"`

	// Description explains what this step does and why, in one sentence.
	Description string `json:"description"`
}

// Workflow describes an end-to-end sequence of topo commands a user would
// run to accomplish a goal.
type Workflow struct {
	// Name is the short identifier used to look up a workflow on the CLI
	// (e.g. "try-example"). Lowercase, hyphen-separated.
	Name string `json:"name"`

	// Title is a short human-readable label.
	Title string `json:"title"`

	// When describes the situation in which a user should reach for this
	// workflow. Single sentence, no trailing period.
	When string `json:"when"`

	// Steps are the ordered commands that make up the workflow.
	Steps []Step `json:"steps"`

	// SeeAlso lists related workflow names a user might want next.
	SeeAlso []string `json:"see_also,omitempty"`
}

// All is the catalogue of workflows shipped with topo.
//
// Workflows are listed in roughly the order a new user would encounter
// them: first-time host setup, then trying an example, then building from
// scratch, then the dev inner loop, then teardown.
var All = []Workflow{
	{
		Name:  "host-setup",
		Title: "Prepare a new target host",
		When:  "You have a fresh edge device and need to make it ready for topo deployments",
		Steps: []Step{
			{
				Command:     "topo setup-keys --target user@host",
				Description: "Generate SSH keys for the target and install the public key on the host",
			},
			{
				Command:     "topo install --target user@host",
				Description: "Install the container runtime components topo needs on the target",
			},
			{
				Command:     "topo health --target user@host",
				Description: "Verify the target's container engine and SSH connectivity are healthy",
			},
		},
		SeeAlso: []string{"try-example", "build-from-scratch"},
	},
	{
		Name:  "try-example",
		Title: "Try topo with a ready-made example",
		When:  "You want the shortest possible path from zero to a running deployment",
		Steps: []Step{
			{
				Command:     "topo clone hello-world",
				Description: "Clone an example project into the current directory",
			},
			{
				Command:     "cd hello-world",
				Description: "Enter the cloned project so subsequent commands find its compose file",
			},
			{
				Command:     "topo deploy --target user@host",
				Description: "Build, transfer, and start the project's services on the target host",
			},
		},
		SeeAlso: []string{"host-setup", "dev-loop", "cleanup"},
	},
	{
		Name:  "build-from-scratch",
		Title: "Build a new project from templates",
		When:  "You are creating a new compose project and want to assemble it from topo's service templates",
		Steps: []Step{
			{
				Command:     "topo init",
				Description: "Initialise a new compose project in the current directory",
			},
			{
				Command:     "topo templates --target user@host",
				Description: "List available service templates, annotated with target compatibility",
			},
			{
				Command:     "topo extend <template-name>",
				Description: "Add all services from a template (by name, git URL, or local path) to your compose file",
			},
			{
				Command:     "topo deploy --target user@host",
				Description: "Deploy the assembled project to the target host",
			},
		},
		SeeAlso: []string{"try-example", "dev-loop"},
	},
	{
		Name:  "dev-loop",
		Title: "Iterate on a single service",
		When:  "You are actively developing one service and want fast build-run-teardown cycles in the foreground",
		Steps: []Step{
			{
				Command:     "topo run --target user@host --service <service-name>",
				Description: "Build, transfer, and run a single service to completion, streaming its output, then tear it down",
			},
		},
		SeeAlso: []string{"try-example", "cleanup"},
	},
	{
		Name:  "cleanup",
		Title: "Tear down a deployment",
		When:  "You are done with a deployment and want to stop it or remove individual services",
		Steps: []Step{
			{
				Command:     "topo stop --target user@host",
				Description: "Stop a currently running deployment on the target",
			},
			{
				Command:     "topo service remove <compose-filepath> <service-name>",
				Description: "Remove a single service from a compose file locally",
			},
		},
		SeeAlso: []string{"dev-loop"},
	},
}

// Get returns the workflow with the given name, or nil if no such workflow
// exists.
func Get(name string) *Workflow {
	for i := range All {
		if All[i].Name == name {
			return &All[i]
		}
	}
	return nil
}

// Names returns the names of all workflows in declaration order.
func Names() []string {
	names := make([]string, len(All))
	for i := range All {
		names[i] = All[i].Name
	}
	return names
}
