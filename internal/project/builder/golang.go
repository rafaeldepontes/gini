package builder

import (
	"context"
	_ "embed"
	"os"
	"path"
	"path/filepath"
	"text/template"

	"github.com/rafaeldepontes/gini/internal/project/builder/templates"
)

const (
	// Files
	GoModFile  = "go.mod"
	MainGoFile = "main.go"
)

//go:embed templates/go.mod.tmpl
var goModTemplate string

// createGoMod literally just creates the 'go.mod'
func createGoMod(ctx context.Context, app Application) error {
	name := path.Join(app.projectName, GoModFile)

	if !isRoot(app.projectName) {
		// If the directory already exists, the system will delete the old dir.
		// To prevent this, we are ignoring the error. But I still want to find
		// a way to handle this... For now, this approach works.
		_ = os.Mkdir(app.projectName, DefaultDirectoryMode)
	}

	app.Log.Info("Git username: ")
	gitUsername, err := scanLine(ctx)
	if err != nil {
		return err
	}

	file, err := os.Create(name)
	if err != nil {
		return err
	}
	defer file.Close()

	goModT, err := template.New(name).Parse(goModTemplate)
	if err != nil {
		return err
	}

	templateData := make(map[string]string)
	templateData["ProjectName"] = app.projectName
	if isRoot(app.projectName) {
		dir, _ := os.Getwd()
		templateData["ProjectName"] = filepath.Base(dir)
	}

	templateData["Username"] = gitUsername

	if err := goModT.Execute(file, templateData); err != nil {
		return err
	}

	main_go, err := os.Create(path.Join(app.projectName, MainGoFile))
	if err != nil {
		return err
	}
	defer main_go.Close()

	_, err = main_go.Write([]byte("package main\n\nfunc main() {\n\n}\n"))
	if err != nil {
		return err
	}

	return nil
}

// addGolangCompose writes into the docker compose the Golang service if the user
// has one
func addGolangCompose(app Application) error {
	file, err := os.OpenFile(
		path.Join(app.projectName, DockerCompose),
		os.O_RDWR|os.O_APPEND,
		DefaultFileMode,
	)
	if err != nil {
		return err
	}
	defer file.Close()

	_, err = file.Write(templates.GolangProjectComposeFirstHalf)
	if err != nil {
		return err
	}

	_, err = file.Write(templates.DependsOnTemplate)
	if err != nil {
		return err
	}

	// Depends-on logic
	for name := range app.docker.dependsOn {
		if _, err := file.Write(templates.DependsOn[name]); err != nil {
			return err
		}
	}

	_, err = file.Write(templates.GolangProjectComposeSecondHalf)
	if err != nil {
		return err
	}
	return nil
}

// isRoot checks if the project name is one of the valid inputs for a root dir.
func isRoot(sapp string) bool {
	return sapp == "" || sapp == "." || sapp == "/" || sapp == "./"
}
