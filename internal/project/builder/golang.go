package builder

import (
	"context"
	_ "embed"
	"os"
	"path"
	"path/filepath"
	"text/template"
)

const (
	// Files
	GoModFile  = "go.mod"
	MainGoFile = "main.go"
)

//go:embed templates/go.mod.tmpl
var goModTemplate string

//go:embed templates/main.go.tmpl
var mainGoTemplate []byte

func createGoMod(ctx context.Context, app Application) error {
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

	return writeGoFiles(app, gitUsername)
}

func writeGoFiles(app Application, gitUsername string) error {
	name := path.Join(app.projectName, GoModFile)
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

	_, err = main_go.Write(mainGoTemplate)
	if err != nil {
		return err
	}

	return nil
}

func addGolangCompose(app Application) error {
	return appendCompose(app.projectName, "golang-project", app.docker.dependsOn)
}

func isRoot(src string) bool {
	return src == "" || src == "." || src == "/" || src == "./"
}
