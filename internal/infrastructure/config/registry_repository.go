package config

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/GrundIO/grund/internal/application/ports"
	"github.com/GrundIO/grund/internal/domain/service"
	"gopkg.in/yaml.v3"
)

// ServiceRegistryRepositoryImpl implements ServiceRegistryRepository
type ServiceRegistryRepositoryImpl struct {
	servicesPath string
	baseDir      string // directory of the services file; relative service paths resolve against it
	registry     *ServiceRegistryDTO
}

// NewServiceRegistryRepository creates a new registry repository
func NewServiceRegistryRepository(servicesPath string) (ports.ServiceRegistryRepository, error) {
	data, err := os.ReadFile(servicesPath)
	if err != nil {
		return nil, fmt.Errorf("failed to read services.yaml: %w", err)
	}

	var registry ServiceRegistryDTO
	if err := yaml.Unmarshal(data, &registry); err != nil {
		return nil, fmt.Errorf("failed to parse services.yaml: %w", err)
	}

	absServicesPath, err := filepath.Abs(servicesPath)
	if err != nil {
		return nil, fmt.Errorf("failed to resolve services.yaml path: %w", err)
	}

	return &ServiceRegistryRepositoryImpl{
		servicesPath: servicesPath,
		baseDir:      filepath.Dir(absServicesPath),
		registry:     &registry,
	}, nil
}

// GetServicePath returns the local path for a service
func (r *ServiceRegistryRepositoryImpl) GetServicePath(name service.ServiceName) (string, error) {
	entry, ok := r.registry.Services[string(name)]
	if !ok {
		return "", fmt.Errorf("service %s not found in registry", name)
	}

	return r.resolvePath(entry.Path)
}

// resolvePath expands ~ to the home directory and resolves a relative path
// against the directory of the services file, so a services.yaml committed in
// a monorepo can use paths like ./services/api.
func (r *ServiceRegistryRepositoryImpl) resolvePath(path string) (string, error) {
	if path == "" {
		return "", nil
	}
	if path[0] == '~' {
		home, err := os.UserHomeDir()
		if err != nil {
			return "", fmt.Errorf("failed to get home directory: %w", err)
		}
		return filepath.Join(home, path[1:]), nil
	}
	if !filepath.IsAbs(path) {
		return filepath.Join(r.baseDir, path), nil
	}
	return path, nil
}

// GetAllServices returns all service entries
func (r *ServiceRegistryRepositoryImpl) GetAllServices() (map[service.ServiceName]ports.ServiceEntry, error) {
	result := make(map[service.ServiceName]ports.ServiceEntry)
	for name, entry := range r.registry.Services {
		path, err := r.resolvePath(entry.Path)
		if err != nil {
			return nil, err
		}
		result[service.ServiceName(name)] = ports.ServiceEntry{
			Repo: entry.Repo,
			Path: path,
		}
	}
	return result, nil
}

// ServiceRegistryDTO is the DTO for services.yaml
type ServiceRegistryDTO struct {
	Version      string                     `yaml:"version"`
	Services     map[string]ServiceEntryDTO `yaml:"services"`
	PathDefaults PathDefaultsDTO            `yaml:"path_defaults"`
}

type ServiceEntryDTO struct {
	Repo string `yaml:"repo"`
	Path string `yaml:"path"`
}

type PathDefaultsDTO struct {
	Base string `yaml:"base"`
}
