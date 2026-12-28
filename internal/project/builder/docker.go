package builder

import (
	"context"
	_ "embed"
	"os"
	"path"
	"text/template"

	"github.com/rafaeldepontes/gini/internal/log"
)

//go:embed templates/Dockerfile.tmpl
var dockerFileTemplate []byte

//go:embed templates/docker-compose.yml.tmpl
var dockerComposeTemplate string

const (
	DockerCompose = "docker-compose.yml"
	DockerFile    = "Dockerfile"
)

func dockerFlow(ctx context.Context, app Application) error {
	want, err := hasDocker(ctx, app.Log)
	if err != nil {
		return err
	}

	if want {
		if err := createDocker(app.projectName); err != nil {
			return err
		}

		if err := messageBrokerFlow(ctx, app); err != nil {
			return err
		}

		if err := databaseFlow(ctx, app); err != nil {
			return err
		}

		// TODO: Add the ToolStack here for anyone that wants to use AWS.

		return finishDocker(app)
	}

	return nil
}

func finishDocker(app Application) error {
	if err := addGolangCompose(app); err != nil {
		return err
	}
	return createVolumes(app)
}

// hasDocker handles the logic behind the docker-compose and the dockerfile, it appears only once at the start.
func hasDocker(ctx context.Context, log log.Logger) (bool, error) {
	want, err := askUser(ctx, log, " Are you going to use Docker? (y/n) ")
	if err != nil {
		return false, err
	}

	return want, nil
}

func createDocker(name string) error {
	pathNameDF := path.Join(name, DockerFile)

	if err := os.WriteFile(
		pathNameDF,
		dockerFileTemplate,
		DefaultFileMode,
	); err != nil {
		return err
	}

	pathNameDC := path.Join(name, DockerCompose)

	if err := os.WriteFile(pathNameDC, nil, DefaultFileMode); err != nil {
		return err
	}

	return appendCompose(name, "header", nil)
}

func appendCompose(projectName, name string, data any) error {
	composeT, err := template.New(DockerCompose).Parse(dockerComposeTemplate)
	if err != nil {
		return err
	}

	f, err := os.OpenFile(
		path.Join(projectName, DockerCompose),
		os.O_WRONLY|os.O_APPEND,
		DefaultFileMode,
	)
	if err != nil {
		return err
	}
	defer f.Close()

	return composeT.ExecuteTemplate(f, name, data)
}
