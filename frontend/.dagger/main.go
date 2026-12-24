// A generated module for Frontend functions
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
	telemetry "github.com/dagger/otel-go"
	"golang.org/x/sync/errgroup"
)

const (
	nodeVersion = "node:22-alpine"
)

type Frontend struct {
	// +private
	RootSrc *core.Directory
	Src     *core.Directory
}

func New(
	ws *core.Workspace,
) *Frontend {
	return &Frontend{
		RootSrc: ws.Directory("/", core.WorkspaceDirectoryOpts{Gitignore: true}),
		Src:     ws.Directory("/frontend", core.WorkspaceDirectoryOpts{Gitignore: true}),
	}
}

// +check
func (m *Frontend) BuildCheck(ctx context.Context) error {
	plt, err := core.DefaultPlatform(ctx)
	if err != nil {
		return err
	}

	ctr, err := m.build(ctx, plt)
	if err != nil {
		return err
	}

	_, err = ctr.Sync(ctx)
	return err
}

func (m *Frontend) build(
	ctx context.Context,
	platform core.Platform,
) (_ *core.Container, rerr error) {
	ctx, span := Tracer().Start(ctx, "build: "+string(platform))
	defer telemetry.EndWithCause(span, &rerr)

	build := m.buildCtr().
		WithExec([]string{"npm", "install"}).
		WithExec([]string{"npm", "run", "build"}).
		Directory("build")

	return core.NewContainer(core.ContainerOpts{
		Platform: platform,
	}).
		From(nodeVersion).
		WithMountedCache("/root/.npm", core.NewCacheVolume("npm-build-cache")).
		WithWorkdir("/app").
		WithFiles(".", []*core.File{m.Src.File("package.json"), m.Src.File("package-lock.json")}).
		WithExec([]string{"npm", "install", "--omit=dev"}).
		WithDirectory("build", build).
		WithEntrypoint([]string{"node", "build"}).Sync(ctx)
}

func (m *Frontend) buildCtr() *core.Container {
	return core.NewContainer().
		From(nodeVersion).
		WithMountedCache("/root/.npm", core.NewCacheVolume("npm-build-cache")).
		WithWorkdir("/app").
		WithDirectory(".", m.RootSrc).
		WithWorkdir("frontend")
}

// +cache="never"
func (m *Frontend) Publish(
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
		Publish(ctx, fmt.Sprintf("ghcr.io/chrisjpalmer/shoppinglist/frontend:%s", tag), core.ContainerPublishOpts{
			PlatformVariants: ctrs,
		})

	if err != nil {
		return err
	}

	return nil
}
