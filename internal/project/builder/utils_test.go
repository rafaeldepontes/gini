package builder

import (
	"context"
	"os"
	"path/filepath"
	"testing"
)

func TestToPascalCase(t *testing.T) {
	tests := []struct {
		input string
		want  string
	}{
		{"", ""},
		{" \t", ""},
		{"gini", "Gini"},
		{"my-project", "My-Project"},
		{"my_project.name", "My_Project.Name"},
		{"go--app", "Go--App"},
		{"ação", "Ação"},
	}
	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			if got := toPascalCase(tt.input); got != tt.want {
				t.Errorf("toPascalCase(%q) = %q, want %q", tt.input, got, tt.want)
			}
		})
	}
}

func TestIsRoot(t *testing.T) {
	for _, input := range []string{"", ".", "/", "./"} {
		if !isRoot(input) {
			t.Errorf("isRoot(%q) = false, want true", input)
		}
	}
	for _, input := range []string{"my-project", "./my-project", "..", " "} {
		if isRoot(input) {
			t.Errorf("isRoot(%q) = true, want false", input)
		}
	}
}

func TestRevertChangesRemovesOnlyGeneratedProject(t *testing.T) {
	t.Chdir(t.TempDir())
	for _, dir := range []string{"generated", "existing"} {
		if err := os.Mkdir(dir, 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, "main.go"), []byte("package main\n"), 0644); err != nil {
			t.Fatal(err)
		}
	}
	app := Application{projectName: "generated"}
	if err := app.RevertChanges(); err != nil {
		t.Fatal(err)
	}
	assertMissing(t, ".", "generated")
	if got := readGenerated(t, "existing", "main.go"); got != "package main\n" {
		t.Fatalf("unrelated file was modified: %q", got)
	}
}

func TestRevertChangesWithoutProjectName(t *testing.T) {
	t.Chdir(t.TempDir())
	if err := os.WriteFile("existing.txt", []byte("keep"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := (Application{}).RevertChanges(); err != nil {
		t.Fatal(err)
	}
	if got := readGenerated(t, ".", "existing.txt"); got != "keep" {
		t.Fatalf("unrelated file was modified: %q", got)
	}
}

func TestGeneratorsReturnFileErrors(t *testing.T) {
	app := Application{projectName: filepath.Join(t.TempDir(), "missing"), docker: newDocker()}
	tests := []struct {
		name string
		run  func() error
	}{
		{"Dockerfile", func() error { return createDocker(app.projectName) }},
		{"Compose", func() error { return createGenericCompose(app, "redis-compose") }},
		{"Nix", func() error { return createNixFiles(app, true) }},
		{"Nix gitignore", func() error { return createDerivationGitignore(app) }},
		{"Git environment", func() error { return createGitEnv(context.Background(), app) }},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := tt.run(); err == nil {
				t.Error("expected error when project directory does not exist")
			}
		})
	}
	if len(app.docker.dependsOn) != 0 || len(app.docker.volumes) != 0 {
		t.Error("failed generation must not register a service")
	}
}
