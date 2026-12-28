package builder

func createVolumes(rc RootCmd) error {
	return appendCompose(rc.projectName, "volumes", rc.docker.volumes)
}
