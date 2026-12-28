package builder

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

type promptAnswer struct {
	prompt string
	answer string
}

// Answer each prompt separately because the CLI reads stdin one question at a time.
// This exercises the real Cobra command and its generators without starting Docker or Nix.
func runCommand(t *testing.T, args []string, answers ...promptAnswer) (string, error) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	inputReader, inputWriter, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	defer inputReader.Close()
	defer inputWriter.Close()
	outputReader, outputWriter, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	defer outputReader.Close()
	defer outputWriter.Close()

	oldStdin, oldStdout := os.Stdin, os.Stdout
	os.Stdin, os.Stdout = inputReader, outputWriter
	defer func() { os.Stdin, os.Stdout = oldStdin, oldStdout }()
	stop := context.AfterFunc(ctx, func() { _ = inputWriter.Close() })
	defer stop()

	type result struct {
		output   string
		answered int
		err      error
	}
	done := make(chan result, 1)
	go func() {
		var output strings.Builder
		var next, offset int
		var writeErr error
		buf := make([]byte, 1024)
		for {
			n, readErr := outputReader.Read(buf)
			output.Write(buf[:n])
			if writeErr == nil && next < len(answers) && strings.Contains(output.String()[offset:], answers[next].prompt) {
				_, writeErr = fmt.Fprintln(inputWriter, answers[next].answer)
				if writeErr != nil {
					cancel()
				} else {
					next++
					offset = output.Len()
				}
			}
			if readErr != nil {
				if !errors.Is(readErr, io.EOF) && writeErr == nil {
					writeErr = readErr
				}
				done <- result{output.String(), next, writeErr}
				return
			}
		}
	}()

	app := NewApplication()
	app.cmd.SetArgs(args)
	commandErr := app.ExecuteContext(ctx)
	if err := outputWriter.Close(); err != nil {
		t.Fatal(err)
	}
	captured := <-done
	if captured.err != nil {
		t.Fatalf("could not interact with CLI: %v\n%s", captured.err, captured.output)
	}
	if ctx.Err() != nil {
		t.Fatalf("CLI timed out after %d/%d answers:\n%s", captured.answered, len(answers), captured.output)
	}
	if captured.answered != len(answers) {
		t.Fatalf("answered %d/%d prompts:\n%s", captured.answered, len(answers), captured.output)
	}
	return captured.output, commandErr
}

func readGenerated(t *testing.T, dir, name string) string {
	t.Helper()
	content, err := os.ReadFile(filepath.Join(dir, name))
	if err != nil {
		t.Fatal(err)
	}
	return strings.ReplaceAll(string(content), "\r\n", "\n")
}

func assertContains(t *testing.T, content string, snippets ...string) {
	t.Helper()
	for _, snippet := range snippets {
		if !strings.Contains(content, snippet) {
			t.Errorf("missing %q in:\n%s", snippet, content)
		}
	}
}

func assertMissing(t *testing.T, dir string, names ...string) {
	t.Helper()
	for _, name := range names {
		if _, err := os.Stat(filepath.Join(dir, name)); !errors.Is(err, os.ErrNotExist) {
			t.Errorf("expected %s to be absent, got %v", name, err)
		}
	}
}

func isolateGit(t *testing.T) {
	t.Helper()
	t.Setenv("GIT_CONFIG_NOSYSTEM", "1")
	t.Setenv("GIT_CONFIG_GLOBAL", filepath.Join(t.TempDir(), "gitconfig"))
}

func TestBuildMinimalProject(t *testing.T) {
	t.Chdir(t.TempDir())
	isolateGit(t)
	output, err := runCommand(t, []string{"build"},
		promptAnswer{"Project name:", "my-project"},
		promptAnswer{"Git username:", "gopher"},
		promptAnswer{"Are you going to use Docker?", "n"},
		promptAnswer{"Are you going to use Nix?", "n"},
	)
	if err != nil {
		t.Fatal(err)
	}
	assertContains(t, output, "Build completed successfully")
	assertContains(t, readGenerated(t, "my-project", "go.mod"), "module github.com/gopher/my-project\n", "go 1.27.0")
	assertContains(t, readGenerated(t, "my-project", "main.go"), "package main", "func main()")
	assertContains(t, readGenerated(t, "my-project", "README.md"), "# My-Project", "Project built with [Gini]")
	assertContains(t, readGenerated(t, "my-project", ".gitignore"), "*.exe\n", ".env\n")
	assertMissing(t, "my-project", "Dockerfile", "docker-compose.yml", "flake.nix", "default.nix", "shell.nix")
	if _, err := exec.LookPath("git"); err == nil {
		assertContains(t, readGenerated(t, "my-project", filepath.Join(".git", "HEAD")), "ref: refs/heads/main")
	}
}

func TestBuildWithDockerAndNix(t *testing.T) {
	t.Chdir(t.TempDir())
	isolateGit(t)
	output, err := runCommand(t, []string{"b"},
		promptAnswer{"Project name:", "full-project"},
		promptAnswer{"Git username:", "gopher"},
		promptAnswer{"Are you going to use Docker?", " Y "},
		promptAnswer{"Do you want a message broker", "y"},
		promptAnswer{"Select one or more message broker", "1, 2"},
		promptAnswer{"Do you want a database", "y"},
		promptAnswer{"Select one or more databases", "1, 2, 3, 4, 5"},
		promptAnswer{"Are you going to use Nix?", "y"},
		promptAnswer{"Do you want to create compatibility files", "y"},
	)
	if err != nil {
		t.Fatal(err)
	}
	assertContains(t, output, "Build completed successfully")
	assertContains(t, readGenerated(t, "full-project", "Dockerfile"), "FROM golang:", `ENTRYPOINT ["/app"]`)
	compose := readGenerated(t, "full-project", "docker-compose.yml")
	assertContains(t, compose, "\n  postgres:\n", "\n  mysql:\n", "\n  sqlserver:\n", "\n  mongo:\n", "\n  mongo-express:\n", "\n  redis-compose:\n", "\n  kafka:\n", "\n  zookeeper:\n", "\n  rabbitmq:\n", "\n  golang-project:\n")
	assertContains(t, compose, "    depends_on:\n      - kafka\n      - mongo\n      - mysql\n      - postgres\n      - rabbitmq\n      - redis-compose\n      - sqlserver\n", "\nvolumes:\n  mongo:\n  mysql:\n  postgres:\n  sqlserver:\n")
	assertContains(t, readGenerated(t, "full-project", "flake.nix"), `projectNameStr = "full-project";`, `url = "github:NixOS/flake-compat";`)
	assertContains(t, readGenerated(t, "full-project", "default.nix"), ").defaultNix")
	assertContains(t, readGenerated(t, "full-project", "shell.nix"), ").shellNix")
	assertContains(t, readGenerated(t, "full-project", ".gitignore"), "/out\n", ".env\n")
}

func TestBuildWithInvalidServiceChoices(t *testing.T) {
	t.Chdir(t.TempDir())
	isolateGit(t)
	output, err := runCommand(t, []string{"build"},
		promptAnswer{"Project name:", "fallback"},
		promptAnswer{"Git username:", ""},
		promptAnswer{"Are you going to use Docker?", "y"},
		promptAnswer{"Do you want a message broker", "y"},
		promptAnswer{"Select one or more message broker", "99"},
		promptAnswer{"Do you want a database", "y"},
		promptAnswer{"Select one or more databases", "99"},
		promptAnswer{"Are you going to use Nix?", "y"},
		promptAnswer{"Do you want to create compatibility files", "n"},
	)
	if err != nil {
		t.Fatal(err)
	}
	assertContains(t, output, "using RabbitMQ as the default", "using PostgreSQL as the default")
	assertContains(t, readGenerated(t, "fallback", "go.mod"), "module github.com/username/example\n")
	compose := readGenerated(t, "fallback", "docker-compose.yml")
	assertContains(t, compose, "\n  rabbitmq:\n", "\n  postgres:\n", "    depends_on:\n      - postgres\n      - rabbitmq\n", "\nvolumes:\n  postgres:\n")
	if strings.Contains(compose, "\n  kafka:\n") || strings.Contains(compose, "\n  mysql:\n") {
		t.Errorf("unexpected fallback services:\n%s", compose)
	}
	flake := readGenerated(t, "fallback", "flake.nix")
	if strings.Contains(flake, "github:NixOS/flake-compat") {
		t.Error("flake compatibility was generated despite being disabled")
	}
	assertMissing(t, "fallback", "default.nix", "shell.nix")
}

func TestBuildInCurrentDirectoryWithoutGit(t *testing.T) {
	root := filepath.Join(t.TempDir(), "existing-project")
	if err := os.Mkdir(root, 0755); err != nil {
		t.Fatal(err)
	}
	t.Chdir(root)
	t.Setenv("PATH", "")
	output, err := runCommand(t, []string{"build"},
		promptAnswer{"Project name:", "."},
		promptAnswer{"Git username:", "gopher"},
		promptAnswer{"Are you going to use Docker?", "y"},
		promptAnswer{"Do you want a message broker", "n"},
		promptAnswer{"Do you want a database", "n"},
		promptAnswer{"Are you going to use Nix?", "n"},
	)
	if err != nil {
		t.Fatal(err)
	}
	assertContains(t, output, "user doesn't have git installed", "Build completed successfully")
	assertContains(t, readGenerated(t, root, "go.mod"), "module github.com/gopher/existing-project\n")
	assertContains(t, readGenerated(t, root, "README.md"), "# Existing-Project")
	compose := readGenerated(t, root, "docker-compose.yml")
	assertContains(t, compose, "\n  golang-project:\n")
	if strings.Contains(compose, "depends_on:") || strings.Contains(compose, "volumes:") {
		t.Errorf("unexpected empty services configuration:\n%s", compose)
	}
	assertMissing(t, root, ".git", "flake.nix")
}

func TestVersionCommand(t *testing.T) {
	for _, arg := range []string{"version", "v"} {
		t.Run(arg, func(t *testing.T) {
			output, err := runCommand(t, []string{arg})
			if err != nil {
				t.Fatal(err)
			}
			assertContains(t, output, "gini version "+Version)
		})
	}
}

func TestUpdateWithoutGo(t *testing.T) {
	t.Chdir(t.TempDir())
	t.Setenv("PATH", "")
	_, err := runCommand(t, []string{"update"})
	if err == nil || !strings.Contains(err.Error(), "go install failed") {
		t.Fatalf("expected update error without Go, got %v", err)
	}
}
