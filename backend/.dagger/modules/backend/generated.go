package main

import (
	"context"
	"fmt"

	core "dagger.io/dagger/core"
)

// GenerateProtos - generate protobuf codegen from .proto files
// +generate
func (m *Backend) GenerateProtos() *core.Changeset {
	gen := core.NewContainer().
		From("bufbuild/buf:1.65.0").
		WithExec([]string{"apk", "add", "--no-cache", "protobuf-dev"}).
		WithWorkdir("workdir").
		WithDirectory("proto", m.Src.Directory("proto")).
		WithFiles(".", []*core.File{m.Src.File("buf.yaml"), m.Src.File("buf.gen.yaml")}).
		WithExec([]string{"buf", "generate"}).
		Directory("genpb")

	return m.RootSrc.WithDirectory("backend/genpb", gen).Changes(m.RootSrc)
}

// GenerateSqlc - generate sqlc codegen from .sql files
// +generate
func (m *Backend) GenerateSqlc() *core.Changeset {
	gensql := core.NewContainer().
		From("sqlc/sqlc:1.29.0").
		WithWorkdir("workdir").
		WithDirectory("sql", m.Src.Directory("sql")).
		WithFile("sqlc.yaml", m.Src.File("sqlc.yaml")).
		WithExec([]string{"generate"}, core.ContainerWithExecOpts{UseEntrypoint: true}).
		Directory("gensql")

	return m.RootSrc.WithDirectory("backend/gensql", gensql).Changes(m.RootSrc)
}

// GenerateTempl - generate templ codegen from .templ files
// +generate
func (m *Backend) GenerateTempl(ctx context.Context) (*core.Changeset, error) {
	ctr, err := m.buildCtr(ctx)
	if err != nil {
		return nil, fmt.Errorf("error getting build container: %w", err)
	}

	gen := withTemplGenerate(ctr).Directory(".")

	return m.RootSrc.WithDirectory("backend", gen).Changes(m.RootSrc), nil
}

func withTemplGenerate(ctr *core.Container) *core.Container {
	return ctr.WithExec([]string{"go", "tool", "templ", "generate"})
}
