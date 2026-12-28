package builder

func createVolumes(app Application) error {
	return appendCompose(app.projectName, "volumes", app.docker.volumes)
}
