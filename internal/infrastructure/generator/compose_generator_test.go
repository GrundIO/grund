package generator

import (
	"os"
	"testing"

	"github.com/GrundIO/grund/internal/domain/infrastructure"
	"github.com/GrundIO/grund/internal/domain/service"
	"gopkg.in/yaml.v3"
)

func readCompose(t *testing.T, path string) ComposeFile {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("failed to read compose file: %v", err)
	}
	var compose ComposeFile
	if err := yaml.Unmarshal(data, &compose); err != nil {
		t.Fatalf("failed to parse compose file: %v", err)
	}
	return compose
}

func TestGenerate_ServiceWithImageUsesImageWithoutBuild(t *testing.T) {
	port, _ := service.NewPort(8080)
	svc := &service.Service{
		Name:   "api",
		Port:   port,
		Image:  "ghcr.io/org/api:main",
		Health: service.HealthConfig{Endpoint: "/health"},
	}

	gen := NewComposeGenerator(t.TempDir())
	files, err := gen.Generate([]*service.Service{svc}, infrastructure.InfrastructureRequirements{})
	if err != nil {
		t.Fatalf("Generate() returned error: %v", err)
	}

	compose := readCompose(t, files.ServicePaths["api"])
	got := compose.Services["api"]
	if got.Image != "ghcr.io/org/api:main" {
		t.Errorf("Expected image 'ghcr.io/org/api:main', got %q", got.Image)
	}
	if got.Build != nil {
		t.Errorf("Expected no build section, got %+v", got.Build)
	}
}

func TestGenerate_ServiceWithImageAndBuildKeepsBoth(t *testing.T) {
	port, _ := service.NewPort(8080)
	svc := &service.Service{
		Name:   "api",
		Port:   port,
		Image:  "ghcr.io/org/api:main",
		Build:  &service.BuildConfig{Dockerfile: "Dockerfile", Context: "/src/api"},
		Health: service.HealthConfig{Endpoint: "/health"},
	}

	gen := NewComposeGenerator(t.TempDir())
	files, err := gen.Generate([]*service.Service{svc}, infrastructure.InfrastructureRequirements{})
	if err != nil {
		t.Fatalf("Generate() returned error: %v", err)
	}

	got := readCompose(t, files.ServicePaths["api"]).Services["api"]
	if got.Image != "ghcr.io/org/api:main" || got.Build == nil {
		t.Errorf("Expected both image and build, got image %q build %+v", got.Image, got.Build)
	}
}

// A service with no infrastructure has no infrastructure compose file, so its own file
// must be able to create the shared network rather than expect it to exist.
func TestGenerate_ServiceNetworkIsCreatedWhenMissing(t *testing.T) {
	port, _ := service.NewPort(8080)
	svc := &service.Service{
		Name:   "api",
		Port:   port,
		Image:  "ghcr.io/org/api:main",
		Health: service.HealthConfig{Endpoint: "/health"},
	}

	gen := NewComposeGenerator(t.TempDir())
	files, err := gen.Generate([]*service.Service{svc}, infrastructure.InfrastructureRequirements{})
	if err != nil {
		t.Fatalf("Generate() returned error: %v", err)
	}

	network, ok := readCompose(t, files.ServicePaths["api"]).Networks["grund-network"]
	if !ok {
		t.Fatal("Expected grund-network in the service compose file")
	}
	if network.External {
		t.Error("Expected grund-network not to be external, so compose creates it when missing")
	}
	if network.Name != "grund-network" {
		t.Errorf("Expected network name 'grund-network', got %q", network.Name)
	}
}
