// A generated module for Backend functions
//
// This module has been generated via dagger init and serves as a reference to
// basic module structure as you get started with Dagger.
//
// Two functions have been pre-created. You can modify, delete, or add to them,
// as needed. They demonstrate usage of arguments and return types using simple
// echo and grep commands. The functions can be called from the dagger CLI or
// from one of the SDKs.
//
// The first line in this comment block is a short description line and the
// rest is a long description with more detail on the module's purpose or usage,
// if appropriate. All modules should have a short description.

package main

import (
	"context"
	"fmt"

	core "dagger.io/dagger/core"
	"golang.org/x/sync/errgroup"
)

type Backend struct {
	// +private
	RootSrc *core.Directory
	// +private
	Src *core.Directory
}

func New(
	ws *core.Workspace,
) *Backend {
	return &Backend{
		RootSrc: ws.Directory("/", core.WorkspaceDirectoryOpts{Gitignore: true}),
		Src:     ws.Directory("/backend", core.WorkspaceDirectoryOpts{Gitignore: true}),
	}
}

// +cache="never"
func (m *Backend) Publish(
	ctx context.Context,
	tag string,
	registryPassword *core.Secret,
) error {
	plats := []core.Platform{"linux/arm64", "linux/amd64"}

	ctrs := make([]*core.Container, len(plats))

	errg, gctx := errgroup.WithContext(ctx)

	for i, plt := range plats {
		errg.Go(func() error {
			build, err := m.build(gctx, plt)
			if err != nil {
				return err
			}

			ctrs[i] = build

			return nil
		})
	}

	if err := errg.Wait(); err != nil {
		return err
	}

	_, err := core.NewContainer().
		WithRegistryAuth("ghcr.io", "USERNAME", registryPassword).
		Publish(ctx, fmt.Sprintf("ghcr.io/chrisjpalmer/shoppinglist/backend:%s", tag), core.ContainerPublishOpts{
			PlatformVariants: ctrs,
		})

	if err != nil {
		return err
	}

	return nil
}
