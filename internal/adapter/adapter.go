package adapter

import (
	"context"

	"github.com/nazzzus/autosuche/internal/model"
)

// VehicleSource defines the interface for any vehicle data source.
// Implementations must be safe for concurrent use.
type VehicleSource interface {
	// Name returns the human-readable name of the data source.
	Name() string

	// Search queries vehicles matching the given filters.
	// The context should be used for cancellation and timeouts.
	Search(ctx context.Context, filters model.SearchFilters) (*model.SearchResult, error)

	// GetByID retrieves a single vehicle by its ID.
	GetByID(ctx context.Context, id string) (*model.Vehicle, error)

	// HealthCheck verifies the data source is reachable and functional.
	HealthCheck(ctx context.Context) error
}

// SortableSource is an optional interface for sources that support server-side sorting.
type SortableSource interface {
	VehicleSource
	SearchSorted(ctx context.Context, filters model.SearchFilters, field model.SortField, order model.SortOrder) (*model.SearchResult, error)
}

// Registry manages available data sources and provides lookup by name.
type Registry struct {
	sources map[string]VehicleSource
}

// NewRegistry creates a new empty adapter registry.
func NewRegistry() *Registry {
	return &Registry{
		sources: make(map[string]VehicleSource),
	}
}

// Register adds a data source to the registry.
// Overwrites any existing source with the same name.
func (r *Registry) Register(source VehicleSource) {
	r.sources[source.Name()] = source
}

// Get returns a data source by name. Returns nil if not found.
func (r *Registry) Get(name string) VehicleSource {
	return r.sources[name]
}

// List returns the names of all registered sources.
func (r *Registry) List() []string {
	names := make([]string, 0, len(r.sources))
	for name := range r.sources {
		names = append(names, name)
	}
	return names
}

// Default returns the first registered source, or nil if none exist.
func (r *Registry) Default() VehicleSource {
	for _, source := range r.sources {
		return source
	}
	return nil
}
