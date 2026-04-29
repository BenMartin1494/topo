package main

import (
	"fmt"
	"os"
	"runtime"

	"github.com/arm/topo/internal/deploy"
	"github.com/arm/topo/internal/deploy/operation"
	checks "github.com/arm/topo/internal/deploy/project_checks"
	goperation "github.com/arm/topo/internal/operation"
	"github.com/arm/topo/internal/output/logger"
	"github.com/arm/topo/internal/ssh"

	"github.com/spf13/cobra"
)

var (
	runNoRegistry        bool
	runPort              string
	runService           string
	runSkipProjectChecks bool
)

var runCmd = &cobra.Command{
	Use:   "run",
	Short: "Run a service to completion and tear down",
	Long: `Build, transfer, and run a service on the target host, then tear down.

This command performs the following operations in sequence:
  1. Build - Builds container images defined in the compose file on the local host
  2. Pull - Pulls any required images from registries to the local host
  3. Transfer - Transfers built and pulled images and compose file to the target host
  4. Run - Runs the specified service to completion, streaming output
  5. Down - Removes containers after the run completes

Unlike deploy, this command runs a single service in the foreground and
tears down after it exits.

The compose file (compose.yaml) must be in the current working directory.`,
	Args: cobra.ExactArgs(0),
	RunE: func(cmd *cobra.Command, args []string) error {
		cmd.SilenceUsage = true

		portChanged := cmd.Flags().Changed("registry-port")
		if portChanged && runNoRegistry {
			logger.Warn("--registry-port has no effect when --no-registry is set. Define SSH port in your SSH config instead.")
		}

		targetArg, err := requireTarget(cmd)
		if err != nil {
			return err
		}

		composeFile, err := getComposeFileName()
		if err != nil {
			return err
		}

		resolvedPort, err := resolvePort(cmd, runPort)
		if err != nil {
			return err
		}

		if err := validatePort(resolvedPort); err != nil {
			return err
		}

		dest := ssh.NewDestination(targetArg)

		if !runSkipProjectChecks {
			if err := checks.EnsureProjectIsLinuxArm64Ready(composeFile); err != nil {
				return err
			}
		}

		goos := runtime.GOOS
		runOpts := deploy.RunOptions{
			TargetHost: dest,
			Service:    runService,
		}

		if deploy.SupportsRegistry(runNoRegistry, dest) {
			runOpts.Registry = &deploy.RegistryConfig{
				Port:              resolvedPort,
				UseControlSockets: deploy.SupportsSSHControlSockets(goos),
			}
		}

		if runOpts.Registry == nil {
			logger.Warn("registry transfer is not yet supported with this configuration. Falling back to direct transfer.")
		}

		deployment, cleanup := deploy.NewDeploymentRun(composeFile, runOpts)
		teardown := deploy.NewDeploymentDown(composeFile, dest)
		stop := goperation.SetupExitCleanup(os.Stdout, cleanup, os.Exit)

		defer stop()

		runErr := deployment.Run(os.Stdout)
		if err := teardown.Run(os.Stdout); err != nil && runErr == nil {
			return fmt.Errorf("teardown failed: %w", err)
		}
		return runErr
	},
}

func init() {
	addTargetFlag(runCmd)
	runCmd.Flags().StringVarP(&runPort, "registry-port", "p", operation.DefaultRegistryPort, fmt.Sprintf("Registry and SSH tunnel port (can also be set via %s env var)", portEnvVar))
	runCmd.Flags().BoolVar(&runNoRegistry, "no-registry", false, "Disable private registry flow; use direct save/load transfer")
	runCmd.Flags().BoolVar(&runSkipProjectChecks, "skip-project-checks", false, "Skip project compatibility checks for the target platform")
	runCmd.Flags().StringVar(&runService, "service", "", "The service to run")
	_ = runCmd.MarkFlagRequired("service")
	rootCmd.AddCommand(runCmd)
}
