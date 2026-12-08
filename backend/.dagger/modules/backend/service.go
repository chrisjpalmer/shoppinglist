package main

import (
	"context"
	"fmt"

	"dagger.io/dagger/core"
)

const (
	// localBackendPort - the default port that the backend server
	// is served from.
	localBackendPort = 8080
)

// BackendService - runs the backend service inside a container
// +up
func (m *Backend) BackendService(ctx context.Context, ws *core.Workspace) (*core.Service, error) {
	plt, err := core.DefaultPlatform(ctx)
	if err != nil {
		return nil, err
	}

	ctr, err := m.build(ctx, plt)
	if err != nil {
		return nil, fmt.Errorf("error building backend: %w", err)
	}

	return ctr.
		WithMountedDirectory("local", ws.Directory("/backend/local")).
		WithExposedPort(localBackendPort).
		AsService(core.ContainerAsServiceOpts{UseEntrypoint: true}), nil
}
