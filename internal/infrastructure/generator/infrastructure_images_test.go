package generator

import (
	"os"
	"testing"

	"github.com/GrundIO/grund/internal/domain/infrastructure"
	"gopkg.in/yaml.v3"
)

func infraCompose(t *testing.T, opts ...Option) ComposeFile {
	t.Helper()
	infra := infrastructure.InfrastructureRequirements{
		Postgres: &infrastructure.PostgresConfig{Database: "app"},
		SQS:      &infrastructure.SQSConfig{Queues: []infrastructure.QueueConfig{{Name: "jobs"}}},
	}
	gen := NewComposeGenerator(t.TempDir(), opts...)
	files, err := gen.Generate(nil, infra)
	if err != nil {
		t.Fatalf("Generate() returned error: %v", err)
	}
	data, err := os.ReadFile(files.InfrastructurePath)
	if err != nil {
		t.Fatalf("failed to read infrastructure compose: %v", err)
	}
	var compose ComposeFile
	if err := yaml.Unmarshal(data, &compose); err != nil {
		t.Fatalf("failed to parse infrastructure compose: %v", err)
	}
	return compose
}

func TestGenerate_InfrastructureDefaultImages(t *testing.T) {
	compose := infraCompose(t)

	if got := compose.Services["postgres"].Image; got != "postgres:15-alpine" {
		t.Errorf("postgres image = %q, want %q", got, "postgres:15-alpine")
	}
	// latest needs a LocalStack auth token since March 2026; 4.14.0 is the last
	// release that starts without one.
	if got := compose.Services["localstack"].Image; got != "localstack/localstack:4.14.0" {
		t.Errorf("localstack image = %q, want %q", got, "localstack/localstack:4.14.0")
	}
}

func TestGenerate_InfrastructureImageOverrides(t *testing.T) {
	compose := infraCompose(t, WithInfrastructureImages(map[string]string{
		"postgres":   "postgres:17-alpine",
		"localstack": "localstack/localstack:4.13.1",
	}))

	if got := compose.Services["postgres"].Image; got != "postgres:17-alpine" {
		t.Errorf("postgres image = %q, want %q", got, "postgres:17-alpine")
	}
	if got := compose.Services["localstack"].Image; got != "localstack/localstack:4.13.1" {
		t.Errorf("localstack image = %q, want %q", got, "localstack/localstack:4.13.1")
	}
}
