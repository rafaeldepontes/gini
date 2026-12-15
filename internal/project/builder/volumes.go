package builder

import (
	"os"
	"path"

	"github.com/rafaeldepontes/gini/internal/project/builder/templates"
)

// createVolumes is self explanatory...
func createVolumes(app Application) error {
	f, err := os.OpenFile(
		path.Join(app.projectName, DockerCompose),
		os.O_RDWR|os.O_APPEND,
		DefaultFileMode,
	)
	if err != nil {
		return err
	}
	defer f.Close()

	if len(app.docker.volumes) > 0 {
		if _, err = f.Write(templates.VolumeTemplate); err != nil {
			return err
		}
	}

	for name := range app.docker.volumes {
		if _, err := f.Write(templates.Volumes[name]); err != nil {
			return err
		}
	}
	return nil
}
