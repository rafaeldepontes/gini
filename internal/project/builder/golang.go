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

func createGoMod(ctx context.Context, rc RootCmd) error {
	name := path.Join(rc.projectName, GoModFile)

	if !isRoot(rc.projectName) {
		// If the directory already exists, the system will delete the old dir...
		// to prevent this, we are ignoring the error... But I still want to find
		// a way to handle this... For now, this approach works.
		_ = os.Mkdir(rc.projectName, DefaultDirectoryMode)
	}

	rc.Log.Info("Git username: ")
	gitUsername, err := scanLine(ctx)
	if err != nil {
		return err
	}

	f, err := os.Create(name)
	if err != nil {
		return err
	}
	defer f.Close()

	goModT, err := template.New(name).Parse(goModTemplate)
	if err != nil {
		return err
	}

	templateData := make(map[string]string)
	templateData["ProjectName"] = rc.projectName
	if isRoot(rc.projectName) {
		dir, _ := os.Getwd()
		templateData["ProjectName"] = filepath.Base(dir)
	}

	templateData["Username"] = gitUsername

	if err := goModT.Execute(f, templateData); err != nil {
		return err
	}

	main_go, err := os.Create(path.Join(rc.projectName, MainGoFile))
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

func addGolangCompose(rc RootCmd) error {
	return appendCompose(rc.projectName, "golang-project", rc.docker.dependsOn)
}

func isRoot(src string) bool {
	return src == "" || src == "." || src == "/" || src == "./"
}
