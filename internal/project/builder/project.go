package builder

import (
	"context"
	_ "embed"
	"fmt"
	"os"
	"os/exec"

	"github.com/rafaeldepontes/gini/internal/log"
	"github.com/spf13/cobra"
)

//go:embed templates/banner.tmpl
var projectBanner string

var LongDescription string = `Build a Go project interactively or use flags to generate it without prompts.
When using flags, --name is required and optional tools are disabled unless selected.`

const (
	Version              = "2.0.0"
	Name                 = "Gini"
	DefaultFileMode      = 0644
	DefaultDirectoryMode = 0755
)

type docker struct {
	volumes   map[string]struct{}
	dependsOn map[string]struct{}
}

// This should be an interface maybe... But i'm not willing to make this change
// so this will be a struct holding some of the app.log.c and then I will update it
// as needed.
type Application struct {
	projectName string
	cmd         *cobra.Command
	Log         log.Logger
	docker      *docker
}

func newDocker() *docker {
	return &docker{
		volumes:   make(map[string]struct{}),
		dependsOn: make(map[string]struct{}),
	}
}

// NewApplication inits a new application.
func NewApplication() *Application {
	app := &Application{
		Log:    log.NewLogger(),
		docker: newDocker(),
	}

	cmd := &cobra.Command{
		Use:           "gini",
		Version:       Version,
		Short:         "Initialize Go projects",
		SilenceErrors: true,
		SilenceUsage:  true,
	}
	cmd.AddCommand(app.BuildProject())
	cmd.AddCommand(app.Update())
	cmd.AddCommand(app.Version())
	app.Log.Info()

	app.cmd = cmd
	return app
}

// Execute uses the args (os.Args[1:] by default) and run through the command tree finding appropriate matches for commands and then corresponding flags. (I got this description from cobra function...)
func (app Application) Execute() error {
	return app.cmd.Execute()
}

// ExecuteContext is the same as Execute(), but sets the ctx on the command. Retrieve ctx by calling cmd.Context() inside your *Run lifecycle or ValidArgs functions. (I got this description from cobra function...)
func (app Application) ExecuteContext(ctx context.Context) error {
	return app.cmd.ExecuteContext(ctx)
}

func (app Application) SetContext(ctx context.Context) {
	app.cmd.SetContext(ctx)
}

// RevertChanges delete the project's directory
func (app Application) RevertChanges() error {
	if app.projectName != "" {
		return os.RemoveAll(fmt.Sprintf("./%s", app.projectName))
	}
	return nil
}

// BuildProject initialize the workflow to build the project body.
//
// Without flags it asks questions; otherwise it builds from the supplied options.
func (app *Application) BuildProject() *cobra.Command {
	var opts buildOptions
	cmd := &cobra.Command{
		Use:     "build",
		Aliases: []string{"b"},
		Short:   "Build a Go project interactively or with flags",
		Long:    LongDescription,
		Args:    cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			app.Log.PrintBanner(projectBanner)
			ctx := cmd.Context()

			if cmd.Flags().NFlag() > 0 {
				if err := opts.build(cmd, app); err != nil {
					return err
				}
			} else if err := app.buildInteractive(ctx); err != nil {
				return err
			}

			if err := createGitEnv(ctx, *app); err != nil {
				return err
			}

			app.Log.Infoln("Build completed successfully")
			return nil
		},
	}
	opts.register(cmd)
	return cmd
}

func (app *Application) buildInteractive(ctx context.Context) error {
	app.Log.Info("Project name: ")
	projectName, err := scanLine(ctx)
	if err != nil {
		return err
	}
	app.projectName = projectName

	if err := createGoMod(ctx, *app); err != nil {
		return err
	}
	if err := dockerFlow(ctx, *app); err != nil {
		return err
	}
	return nixFlow(ctx, *app)
}

// Update runs "go install github.com/rafaeldepontes/gini@latest"
//
// If any update is available it will be installed.
func (app Application) Update() *cobra.Command {
	return &cobra.Command{
		Use:     "update",
		Aliases: []string{"u"},
		Short:   "Update Gini for the latest version",
		RunE: func(cmd *cobra.Command, args []string) error {
			fmt.Println("Looking for updates...")
			ctx := cmd.Context()

			module := "github.com/rafaeldepontes/gini"

			installCmd := exec.CommandContext(ctx, "go", "install", module+"@latest")

			installCmd.Stdout = os.Stdout
			installCmd.Stderr = os.Stderr

			if err := installCmd.Run(); err != nil {
				return fmt.Errorf("go install failed: %w", err)
			}

			fmt.Println("Updated successfully!")
			return nil
		},
	}
}
