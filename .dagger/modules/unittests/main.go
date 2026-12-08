package main

import (
	"context"
	"fmt"
	"path/filepath"

	"dagger.io/dagger/core"
	"golang.org/x/mod/modfile"
)

// +collection
type Unittests struct {
	// +keys
	Paths []string
}

func New(
	ctx context.Context,
	ws *core.Workspace,
) (*Unittests, error) {
	paths, err := ws.Glob(ctx, "**/tests/go.mod")
	if err != nil {
		return nil, err
	}

	for i := range paths {
		paths[i] = filepath.Dir(paths[i])
	}

	return &Unittests{
		Paths: paths,
	}, nil
}

// +get
func (m *Unittests) Package(path string) *Package {
	return &Package{Path: filepath.Join("/", path)}
}

type Package struct {
	Path string
}

// +check
func (p *Package) Test(ctx context.Context, ws *core.Workspace) error {
	ctr, err := p.testCtr(ctx, ws)
	if err != nil {
		return fmt.Errorf("error getting test container: %w", err)
	}

	_, err = ctr.WithExec([]string{"go", "test", "./..."}).Stdout(ctx)
	if err != nil {
		return fmt.Errorf("error running test: %w", err)
	}

	return nil
}

func (p *Package) testCtr(ctx context.Context, ws *core.Workspace) (*core.Container, error) {
	ver, err := p.goVersion(ctx, ws)
	if err != nil {
		return nil, fmt.Errorf("error getting go version: %w", err)
	}

	return core.NewContainer().
		From("golang:"+ver).
		WithMountedCache("/go/pkg/mod", core.NewCacheVolume("go-cache")).
		WithEnvVariable("CGO_ENABLED", "0").
		WithDirectory("/src", ws.Directory("/")).
		WithWorkdir(filepath.Join("/src", p.Path)), nil
}

func (p *Package) goVersion(ctx context.Context, ws *core.Workspace) (string, error) {
	s, err := ws.File(filepath.Join(p.Path, "go.mod")).Contents(ctx)
	if err != nil {
		return "", fmt.Errorf("error getting file contents: %w", err)
	}

	f, err := modfile.Parse("go.mod", []byte(s), nil)
	if err != nil {
		return "", fmt.Errorf("error parsing go.mod file: %w", err)
	}

	return f.Go.Version, nil
}
