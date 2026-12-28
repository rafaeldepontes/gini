package builder

import (
	"errors"
	"fmt"
	"os"
	"regexp"
	"strings"

	"github.com/spf13/cobra"
)

type buildOptions struct {
	name      string
	username  string
	docker    bool
	databases []string
	brokers   []string
	nix       bool
	nixCompat bool
}

var projectNamePattern = regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9._-]*$`)
var usernamePattern = regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9-]*$`)

func (opts *buildOptions) register(cmd *cobra.Command) {
	flags := cmd.Flags()
	flags.StringVarP(&opts.name, "name", "n", "", "Name of the new project directory (required when using flags)")
	flags.StringVarP(&opts.username, "username", "u", "username", "GitHub username for the Go module")
	flags.BoolVarP(&opts.docker, "docker", "d", false, "Generate Dockerfile and Docker Compose")
	flags.StringSliceVar(&opts.databases, "databases", nil, "Databases: postgres, mysql, sqlserver, mongo, redis (implies --docker)")
	flags.Var(flags.Lookup("databases").Value, "dbs", "Alias for --databases")
	flags.StringSliceVar(&opts.brokers, "brokers", nil, "Message brokers: rabbitmq, kafka (implies --docker)")
	flags.BoolVar(&opts.nix, "nix", false, "Generate a Nix flake")
	flags.BoolVar(&opts.nixCompat, "nix-compat", false, "Generate default.nix and shell.nix (implies --nix)")
}

func (opts *buildOptions) validate(cmd *cobra.Command) error {
	if !projectNamePattern.MatchString(opts.name) || strings.HasSuffix(opts.name, ".") {
		return errors.New("--name must be a new directory name containing letters, numbers, dots, underscores, or hyphens")
	}
	if !usernamePattern.MatchString(opts.username) {
		return errors.New("--username must contain letters, numbers, or hyphens and start with a letter or number")
	}

	var err error
	opts.databases, err = normalizeServices(opts.databases, "database", map[string]string{
		"postgres": "postgres", "postgresql": "postgres", "mysql": "mysql",
		"sqlserver": "sqlserver", "mongo": "mongo", "mongodb": "mongo", "redis": "redis-compose",
	})
	if err != nil {
		return err
	}
	opts.brokers, err = normalizeServices(opts.brokers, "broker", map[string]string{
		"rabbitmq": "rabbitmq", "kafka": "kafka",
	})
	if err != nil {
		return err
	}

	if len(opts.databases) > 0 || len(opts.brokers) > 0 {
		if cmd.Flags().Changed("docker") && !opts.docker {
			return errors.New("--databases/--dbs and --brokers require --docker")
		}
		opts.docker = true
	}
	if opts.nixCompat {
		if cmd.Flags().Changed("nix") && !opts.nix {
			return errors.New("--nix-compat requires --nix")
		}
		opts.nix = true
	}
	return nil
}

func normalizeServices(values []string, kind string, supported map[string]string) ([]string, error) {
	var names []string
	seen := make(map[string]struct{})
	for _, value := range values {
		name, ok := supported[strings.ToLower(strings.TrimSpace(value))]
		if !ok {
			return nil, fmt.Errorf("unsupported %s %q", kind, value)
		}
		if _, exists := seen[name]; !exists {
			names = append(names, name)
			seen[name] = struct{}{}
		}
	}
	return names, nil
}

func (opts buildOptions) build(cmd *cobra.Command, app *Application) error {
	if err := opts.validate(cmd); err != nil {
		return err
	}

	// Only register a directory for rollback after successfully creating it.
	if err := os.Mkdir(opts.name, DefaultDirectoryMode); err != nil {
		if errors.Is(err, os.ErrExist) {
			return fmt.Errorf("project directory %q already exists", opts.name)
		}
		return err
	}
	app.projectName = opts.name
	app.docker = newDocker()

	if err := writeGoFiles(*app, opts.username); err != nil {
		return err
	}
	if opts.docker {
		if err := createDocker(app.projectName); err != nil {
			return err
		}
		for _, name := range opts.brokers {
			if err := createGenericCompose(*app, name); err != nil {
				return err
			}
		}
		for _, name := range opts.databases {
			if name == "redis-compose" {
				if err := createGenericCompose(*app, name); err != nil {
					return err
				}
			} else if err := createCompose(*app, name); err != nil {
				return err
			}
		}
		if err := finishDocker(*app); err != nil {
			return err
		}
	}
	if opts.nix {
		if err := buildNix(*app, opts.nixCompat); err != nil {
			return err
		}
	}
	return nil
}
