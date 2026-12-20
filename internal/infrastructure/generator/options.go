package generator

// Option configures a ComposeGeneratorImpl.
type Option func(*ComposeGeneratorImpl)

// defaultInfrastructureImages are used when the services file sets no image.
// LocalStack is pinned because its latest image needs an auth token since
// March 2026; 4.14.0 is the last release that starts without one.
var defaultInfrastructureImages = map[string]string{
	"postgres":   "postgres:15-alpine",
	"mongodb":    "mongo:6",
	"redis":      "redis:7-alpine",
	"localstack": "localstack/localstack:4.14.0",
}

// WithInfrastructureImages overrides infrastructure images by name
// (postgres, mongodb, redis, localstack).
func WithInfrastructureImages(images map[string]string) Option {
	return func(g *ComposeGeneratorImpl) {
		for name, image := range images {
			if image != "" {
				g.images[name] = image
			}
		}
	}
}

// image returns the image to use for an infrastructure service.
func (g *ComposeGeneratorImpl) image(name string) string {
	return g.images[name]
}
