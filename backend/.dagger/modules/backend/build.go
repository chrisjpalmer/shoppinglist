package main

import (
	"context"
	migrationtools "dagger/backend/internal/dagger/clients/migration-tools"
	"fmt"
	"strings"

	"dagger.io/dagger/core"
	telemetry "github.com/dagger/otel-go"
	"golang.org/x/mod/modfile"
)

// +check
func (m *Backend) BuildCheck(ctx context.Context) error {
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

func (m *Backend) build(ctx context.Context, platform core.Platform) (_ *core.Container, rerr error) {
	ctx, span := Tracer().Start(ctx, "build: "+string(platform))
	defer telemetry.EndWithCause(span, &rerr)

	ctr, err := m.buildCtr(ctx)
	if err != nil {
		return nil, err
	}

	backend := ctr.
		WithEnvVariable("GOOS", "linux").
		WithEnvVariable("GOARCH", arch(platform)).
		WithExec([]string{"go", "build", "-o", "backend", "."}).
		File("backend")

	appCtr := core.NewContainer(core.ContainerOpts{
		Platform: platform,
	}).From("alpine:latest")

	appCtr = migrationtools.New().InstallMigrationTools(appCtr)

	appCtr = appCtr.WithWorkdir("/app").
		WithFile("backend", backend).
		WithEntrypoint([]string{"./backend"})

	appCtr = migrationtools.New().MountSchemaSQL(appCtr, m.RootSrc.File(schemaPath))

	return appCtr.Sync(ctx)
}

func arch(platform core.Platform) string {
	return strings.Split(string(platform), "/")[1]
}

func (m *Backend) buildCtr(ctx context.Context) (*core.Container, error) {
	ver, err := m.goVersion(ctx)
	if err != nil {
		return nil, fmt.Errorf("error getting go version: %w", err)
	}

	return core.NewContainer().
		From("golang:"+ver).
		WithMountedCache("/go/pkg/mod", core.NewCacheVolume("go-cache")).
		WithEnvVariable("CGO_ENABLED", "0").
		WithWorkdir("/src").
		WithDirectory("/src", m.Src), nil

}

func (m *Backend) goVersion(ctx context.Context) (string, error) {
	s, err := m.Src.File("go.mod").Contents(ctx)
	if err != nil {
		return "", fmt.Errorf("error getting file contents: %w", err)
	}

	f, err := modfile.Parse("go.mod", []byte(s), nil)
	if err != nil {
		return "", fmt.Errorf("error parsing go.mod file: %w", err)
	}

	return f.Go.Version, nil
}
