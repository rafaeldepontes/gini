package builder

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestGolangComposeWithoutDependencies(t *testing.T) {
	app := Application{projectName: t.TempDir(), docker: newDocker()}
	if err := createDocker(app.projectName); err != nil {
		t.Fatal(err)
	}
	if err := addGolangCompose(app); err != nil {
		t.Fatal(err)
	}
	if err := createVolumes(app); err != nil {
		t.Fatal(err)
	}
	content, err := os.ReadFile(filepath.Join(app.projectName, DockerCompose))
	if err != nil {
		t.Fatal(err)
	}
	compose := strings.ReplaceAll(string(content), "\r\n", "\n")
	if strings.Contains(compose, "depends_on:") || strings.Contains(compose, "volumes:") {
		t.Fatalf("unexpected empty dependencies or volumes:\n%s", content)
	}
	if !strings.Contains(compose, "  golang-project:\n") {
		t.Fatalf("missing Go service:\n%s", content)
	}
}

func TestDockerComposeWithServices(t *testing.T) {
	app := Application{projectName: t.TempDir(), docker: newDocker()}
	if err := createDocker(app.projectName); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"postgres", "mysql", "sqlserver", "mongo"} {
		if err := createCompose(app, name); err != nil {
			t.Fatal(err)
		}
	}
	for _, name := range []string{"redis-compose", "rabbitmq", "kafka"} {
		if err := createGenericCompose(app, name); err != nil {
			t.Fatal(err)
		}
	}
	if err := addGolangCompose(app); err != nil {
		t.Fatal(err)
	}
	if err := createVolumes(app); err != nil {
		t.Fatal(err)
	}
	content, err := os.ReadFile(filepath.Join(app.projectName, DockerCompose))
	if err != nil {
		t.Fatal(err)
	}
	compose := strings.ReplaceAll(string(content), "\r\n", "\n")
	serviceNames := []string{"postgres", "mysql", "sqlserver", "mongo", "mongo-express", "redis-compose", "rabbitmq", "kafka", "zookeeper", "golang-project"}
	services, volumes, ok := strings.Cut(compose, "\nvolumes:\n")
	if !ok {
		t.Fatalf("missing named volumes:\n%s", compose)
	}
	for _, name := range serviceNames {
		if !strings.Contains(services, "\n  "+name+":\n") {
			t.Errorf("missing service %s", name)
		}
	}
	if !strings.Contains(services, "    depends_on:\n      - kafka\n      - mongo\n      - mysql\n      - postgres\n      - rabbitmq\n      - redis-compose\n      - sqlserver\n") {
		t.Errorf("unexpected Go service dependencies:\n%s", services)
	}
	if volumes != "  mongo:\n  mysql:\n  postgres:\n  sqlserver:\n" {
		t.Errorf("unexpected named volumes:\n%s", volumes)
	}
	dockerfile, err := os.ReadFile(filepath.Join(app.projectName, DockerFile))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(dockerfile), `ENTRYPOINT ["/app"]`) {
		t.Fatalf("missing Dockerfile entrypoint:\n%s", dockerfile)
	}
}
