package main

import core "dagger.io/dagger/core"

// GenerateProtos - generate protobuf codegen from .proto files
// +generate
func (m *Frontend) GenerateProtos() *core.Changeset {
	gen := m.buildCtr().
		WithExec([]string{"npm", "install"}).
		WithExec([]string{"npm", "run", "generate-protos"}).
		Directory("src/gen")

	return m.RootSrc.WithDirectory("frontend/src/gen", gen).Changes(m.RootSrc)
}
