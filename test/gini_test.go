package test

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

func TestGiniCLI(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()

	name, goName := "gini", "go"
	if runtime.GOOS == "windows" {
		name += ".exe"
		goName += ".exe"
	}
	binary := filepath.Join(t.TempDir(), name)
	build := exec.CommandContext(ctx, filepath.Join(runtime.GOROOT(), "bin", goName), "build", "-o", binary, ".")
	build.Dir = ".."
	if output, err := build.CombinedOutput(); err != nil {
		t.Fatalf("build Gini: %v\n%s", err, output)
	}

	t.Run("version", func(t *testing.T) {
		cmd := exec.CommandContext(ctx, binary, "version")
		cmd.Dir = t.TempDir()
		output, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("gini version: %v\n%s", err, output)
		}
		if !strings.Contains(string(output), "gini version ") {
			t.Fatalf("version not displayed: %s", output)
		}
	})

	t.Run("unknown command", func(t *testing.T) {
		dir := t.TempDir()
		file := filepath.Join(dir, "existing.txt")
		if err := os.WriteFile(file, []byte("keep"), 0644); err != nil {
			t.Fatal(err)
		}
		cmd := exec.CommandContext(ctx, binary, "not-a-command")
		cmd.Dir = dir
		output, err := cmd.CombinedOutput()
		var exitErr *exec.ExitError
		if !errors.As(err, &exitErr) || exitErr.ExitCode() != 1 {
			t.Fatalf("expected exit code 1, got %v\n%s", err, output)
		}
		if !strings.Contains(string(output), "unknown command") {
			t.Fatalf("expected unknown-command error, got %s", output)
		}
		content, err := os.ReadFile(file)
		if err != nil || string(content) != "keep" {
			t.Fatalf("unrelated file changed: %q, %v", content, err)
		}
	})

	t.Run("build flags", func(t *testing.T) {
		dir := t.TempDir()
		t.Setenv("GIT_CONFIG_NOSYSTEM", "1")
		t.Setenv("GIT_CONFIG_GLOBAL", filepath.Join(t.TempDir(), "gitconfig"))
		cmd := exec.CommandContext(ctx, binary, "build", "--name", "sample", "--username", "gopher", "--databases", "redis")
		cmd.Dir = dir
		if output, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("build with flags: %v\n%s", err, output)
		}
		for name, snippet := range map[string]string{
			"go.mod":             "module github.com/gopher/sample",
			"docker-compose.yml": "redis-compose:",
		} {
			content, err := os.ReadFile(filepath.Join(dir, "sample", name))
			if err != nil || !strings.Contains(string(content), snippet) {
				t.Fatalf("unexpected %s: %s, %v", name, content, err)
			}
		}
	})

	t.Run("build flags preserve existing directory on failure", func(t *testing.T) {
		dir := t.TempDir()
		project := filepath.Join(dir, "existing")
		if err := os.Mkdir(project, 0755); err != nil {
			t.Fatal(err)
		}
		file := filepath.Join(project, "go.mod")
		if err := os.WriteFile(file, []byte("keep"), 0644); err != nil {
			t.Fatal(err)
		}
		cmd := exec.CommandContext(ctx, binary, "build", "--name", "existing")
		cmd.Dir = dir
		output, err := cmd.CombinedOutput()
		var exitErr *exec.ExitError
		if !errors.As(err, &exitErr) || exitErr.ExitCode() != 1 || !strings.Contains(string(output), "already exists") {
			t.Fatalf("expected existing-directory error, got %v\n%s", err, output)
		}
		content, err := os.ReadFile(file)
		if err != nil || string(content) != "keep" {
			t.Fatalf("existing project changed: %q, %v", content, err)
		}
	})
}
