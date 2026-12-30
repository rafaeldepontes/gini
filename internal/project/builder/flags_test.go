package builder

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestBuildFlagsMinimal(t *testing.T) {
	t.Chdir(t.TempDir())
	isolateGit(t)
	output, err := runCommand(t, []string{"build", "-n", "minimal"})
	if err != nil {
		t.Fatal(err)
	}
	assertContains(t, output, "Build completed successfully")
	assertContains(t, readGenerated(t, "minimal", "go.mod"), "module github.com/username/minimal\n")
	assertContains(t, readGenerated(t, "minimal", "main.go"), "package main")
	assertContains(t, readGenerated(t, "minimal", "README.md"), "# Minimal")
	assertContains(t, readGenerated(t, "minimal", ".gitignore"), ".env\n")
	assertMissing(t, "minimal", "Dockerfile", "docker-compose.yml", "flake.nix")
}

func TestBuildFlagsAllServices(t *testing.T) {
	t.Chdir(t.TempDir())
	isolateGit(t)
	_, err := runCommand(t, []string{"b", "--name", "full", "-u", "gopher", "--databases", "postgres,mysql,sqlserver,mongo,redis", "--databases", "postgres", "--brokers", "rabbitmq,kafka", "--nix", "--nix-compat"})
	if err != nil {
		t.Fatal(err)
	}
	assertContains(t, readGenerated(t, "full", "go.mod"), "module github.com/gopher/full\n")
	assertContains(t, readGenerated(t, "full", "Dockerfile"), `ENTRYPOINT ["/app"]`)
	compose := readGenerated(t, "full", "docker-compose.yml")
	assertContains(t, compose, "\n  postgres:\n", "\n  mysql:\n", "\n  sqlserver:\n", "\n  mongo:\n", "\n  redis-compose:\n", "\n  rabbitmq:\n", "\n  kafka:\n", "\n  zookeeper:\n", "\n  golang-project:\n")
	if strings.Count(compose, "\n  postgres:\n    image:") != 1 {
		t.Fatalf("duplicate postgres service:\n%s", compose)
	}
	assertContains(t, compose, "    depends_on:\n      - kafka\n      - mongo\n      - mysql\n      - postgres\n      - rabbitmq\n      - redis-compose\n      - sqlserver\n", "\nvolumes:\n  mongo:\n  mysql:\n  postgres:\n  sqlserver:\n")
	assertContains(t, readGenerated(t, "full", "flake.nix"), `projectNameStr = "full";`, `url = "github:NixOS/flake-compat";`)
	assertContains(t, readGenerated(t, "full", "default.nix"), ").defaultNix")
	assertContains(t, readGenerated(t, "full", "shell.nix"), ").shellNix")
	assertContains(t, readGenerated(t, "full", ".gitignore"), "/out\n", ".env\n")
}

func TestBuildFlagsImplicitOptions(t *testing.T) {
	t.Chdir(t.TempDir())
	isolateGit(t)
	_, err := runCommand(t, []string{"build", "--name", "implicit", "--databases", " PostgreSQL , Redis ", "--brokers", "Kafka", "--nix-compat"})
	if err != nil {
		t.Fatal(err)
	}
	assertContains(t, readGenerated(t, "implicit", "docker-compose.yml"), "\n  postgres:\n", "\n  redis-compose:\n", "\n  kafka:\n")
	assertContains(t, readGenerated(t, "implicit", "flake.nix"), `url = "github:NixOS/flake-compat";`)
	assertContains(t, readGenerated(t, "implicit", "shell.nix"), ").shellNix")
}

func TestBuildFlagsNixWithoutServices(t *testing.T) {
	t.Chdir(t.TempDir())
	isolateGit(t)
	_, err := runCommand(t, []string{"build", "--name", "simple", "-x"})
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(readGenerated(t, "simple", "flake.nix"), "github:NixOS/flake-compat") {
		t.Error("compatibility should be disabled by default")
	}
	assertMissing(t, "simple", "Dockerfile", "docker-compose.yml", "default.nix", "shell.nix")
}

func TestBuildFlagsBrokerAlias(t *testing.T) {
	for _, tt := range []struct {
		name string
		args []string
	}{
		{"alias only", []string{"--mbs", "rabbitmq,kafka"}},
		{"both names", []string{"--brokers", "rabbitmq", "--mbs", "kafka,rabbitmq"}},
		{"alias first", []string{"--mbs", "kafka", "--brokers", "rabbitmq"}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			t.Chdir(t.TempDir())
			isolateGit(t)
			_, err := runCommand(t, append([]string{"build", "-n", "project"}, tt.args...))
			if err != nil {
				t.Fatal(err)
			}
			assertContains(t, readGenerated(t, "project", "Dockerfile"), `ENTRYPOINT ["/app"]`)
			compose := readGenerated(t, "project", "docker-compose.yml")
			assertContains(t, compose, "\n  rabbitmq:\n", "\n  kafka:\n", "    depends_on:\n      - kafka\n      - rabbitmq\n")
			if strings.Count(compose, "\n  rabbitmq:\n") != 1 || strings.Contains(compose, "\nvolumes:\n") {
				t.Errorf("unexpected broker configuration:\n%s", compose)
			}
		})
	}
}

func TestBuildFlagsNixCompatAlias(t *testing.T) {
	t.Chdir(t.TempDir())
	isolateGit(t)
	_, err := runCommand(t, []string{"build", "-n", "project", "-c"})
	if err != nil {
		t.Fatal(err)
	}
	assertContains(t, readGenerated(t, "project", "flake.nix"), `url = "github:NixOS/flake-compat";`)
	assertContains(t, readGenerated(t, "project", "default.nix"), ").defaultNix")
	assertContains(t, readGenerated(t, "project", "shell.nix"), ").shellNix")
	assertMissing(t, "project", "Dockerfile", "docker-compose.yml")
}

func TestBuildFlagsDatabaseAlias(t *testing.T) {
	for _, tt := range []struct {
		name string
		args []string
	}{
		{"alias only", []string{"--dbs", "postgres,redis"}},
		{"both names", []string{"--databases", "postgres", "--dbs", "redis,postgres"}},
		{"alias first", []string{"--dbs", "redis", "--databases", "postgres"}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			t.Chdir(t.TempDir())
			isolateGit(t)
			_, err := runCommand(t, append([]string{"build", "--name", "project"}, tt.args...))
			if err != nil {
				t.Fatal(err)
			}
			assertContains(t, readGenerated(t, "project", "Dockerfile"), `ENTRYPOINT ["/app"]`)
			compose := readGenerated(t, "project", "docker-compose.yml")
			assertContains(t, compose, "\n  postgres:\n", "\n  redis-compose:\n", "    depends_on:\n      - postgres\n      - redis-compose\n")
			if strings.Count(compose, "\n  postgres:\n    image:") != 1 {
				t.Errorf("duplicate postgres service:\n%s", compose)
			}
		})
	}
}

func TestBuildFlagsServiceAliases(t *testing.T) {
	t.Chdir(t.TempDir())
	isolateGit(t)
	_, err := runCommand(t, []string{"build", "-n", "canonical", "--dbs", "postgres,mysql,sqlserver,mongo,redis", "--mbs", "rabbitmq,kafka"})
	if err != nil {
		t.Fatal(err)
	}
	_, err = runCommand(t, []string{"build", "-n", "aliases", "--dbs", "PSQL, msql, MSSQL, mdb, RD,postgresql,MYSQL,sqlserver,mongodb,redis", "--mbs", "RMQ,kfk,rabbitmq,Kafka"})
	if err != nil {
		t.Fatal(err)
	}
	want := readGenerated(t, "canonical", "docker-compose.yml")
	got := readGenerated(t, "aliases", "docker-compose.yml")
	if got != want {
		t.Errorf("aliases should generate the same Compose without duplicate services:\n%s", got)
	}
}

func TestBuildFlagsInvalid(t *testing.T) {
	tests := []struct {
		name string
		args []string
		want string
	}{
		{"missing name", []string{"--dbs", "redis"}, "--name"},
		{"empty name", []string{"--name="}, "--name"},
		{"unsafe name", []string{"--name", "../escape"}, "--name"},
		{"current directory", []string{"--name", "."}, "--name"},
		{"invalid username", []string{"--name", "project", "--username", "a/b"}, "--username"},
		{"unknown database", []string{"--name", "project", "--databases", "oracle"}, "unsupported database"},
		{"unknown database alias", []string{"--name", "project", "--dbs", "oracle"}, "unsupported database"},
		{"unknown broker", []string{"--name", "project", "--brokers", "nats"}, "unsupported broker"},
		{"unknown broker alias", []string{"--name", "project", "--mbs", "nats"}, "unsupported broker"},
		{"removed docker flag", []string{"--name", "project", "--docker"}, "unknown flag: --docker"},
		{"removed docker shorthand", []string{"--name", "project", "-d"}, "unknown shorthand flag"},
		{"disabled nix", []string{"--name", "project", "--nix=false", "--nix-compat"}, "--nix"},
		{"disabled nix alias", []string{"--name", "project", "-x=false", "-c"}, "--nix"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Chdir(t.TempDir())
			_, err := runCommand(t, append([]string{"build"}, tt.args...))
			if err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Fatalf("expected error containing %q, got %v", tt.want, err)
			}
			entries, err := os.ReadDir(".")
			if err != nil || len(entries) != 0 {
				t.Fatalf("invalid flags created files: %v, %v", entries, err)
			}
		})
	}
}

func TestBuildFlagsExistingDirectory(t *testing.T) {
	t.Chdir(t.TempDir())
	if err := os.Mkdir("existing", 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join("existing", "go.mod"), []byte("keep"), 0644); err != nil {
		t.Fatal(err)
	}
	_, err := runCommand(t, []string{"build", "--name", "existing"})
	if err == nil || !strings.Contains(err.Error(), "already exists") {
		t.Fatalf("expected existing directory error, got %v", err)
	}
	if got := readGenerated(t, "existing", "go.mod"); got != "keep" {
		t.Fatalf("existing file was overwritten: %q", got)
	}
}
