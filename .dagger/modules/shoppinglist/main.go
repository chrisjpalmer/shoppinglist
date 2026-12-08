// A generated module for Shoppinglist functions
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
	"dagger/shoppinglist/internal/dagger/clients/backend"
	"dagger/shoppinglist/internal/dagger/clients/frontend"
	"dagger/shoppinglist/internal/dagger/clients/helm"
	"fmt"
	"time"

	"dagger.io/dagger/core"
	telemetry "github.com/dagger/otel-go"
	"golang.org/x/sync/errgroup"
	"gopkg.in/yaml.v3"
)

type Shoppinglist struct {
	// +private
	Backend *core.Directory
	// +private
	Frontend *core.Directory
	// +private
	RegistryPassword *core.Secret
	// +private
	KubeEnv *core.Secret
}

func New(
	ws *core.Workspace,
	registryPassword *core.Secret,
	kubeEnv *core.Secret,
) *Shoppinglist {
	src := ws.Directory("/", core.WorkspaceDirectoryOpts{Gitignore: true})

	return &Shoppinglist{
		Backend:          src.Directory("backend"),
		Frontend:         src.Directory("frontend"),
		RegistryPassword: registryPassword,
		KubeEnv:          kubeEnv,
	}
}

// +cache="never"
func (m *Shoppinglist) BuildAndDeploy(
	ctx context.Context,
	ws *core.Workspace,
) error {
	tag := time.Now().Format("20060102-150405")

	if err := m.Build(ctx, ws, tag, m.RegistryPassword); err != nil {
		return fmt.Errorf("error while building: %w", err)
	}

	if err := m.Deploy(ctx, "env1", tag, m.KubeEnv, "http://pipi:30000/", "http://pipi:30001/api", "http://pipi:30001/shopping"); err != nil {
		return fmt.Errorf("error while deploying to kubeEnv1: %w", err)
	}

	return nil
}

// +cache="never"
func (m *Shoppinglist) Deploy(
	ctx context.Context,
	env string,
	tag string,
	kubectlFile *core.Secret,
	planningSiteURL,
	backendURL string,
	shoppingSiteURL string,
) (rerr error) {
	ctx, span := Tracer().Start(ctx, "deploy: "+env)
	defer telemetry.EndWithCause(span, &rerr)

	if err := m.deployBackend(ctx, tag, kubectlFile, planningSiteURL); err != nil {
		return err
	}

	if err := m.deployFrontend(ctx, tag, kubectlFile, backendURL, shoppingSiteURL); err != nil {
		return err
	}

	return nil
}

// +cache="never"
func (m *Shoppinglist) Build(
	ctx context.Context,
	ws *core.Workspace,
	tag string,
	registryPassword *core.Secret,
) (rerr error) {
	ctx, span := Tracer().Start(ctx, "build")
	defer telemetry.EndWithCause(span, &rerr)

	errg, gctx := errgroup.WithContext(ctx)

	errg.Go(func() error { return m.publishBackend(gctx, ws, tag, registryPassword) })

	errg.Go(func() error { return m.publishFrontend(gctx, ws, tag, registryPassword) })

	if err := errg.Wait(); err != nil {
		return err
	}

	return nil
}

func (m *Shoppinglist) publishBackend(ctx context.Context, ws *core.Workspace, tag string, registryPassword *core.Secret) (rerr error) {
	ctx, span := Tracer().Start(ctx, "publish-backend")
	defer telemetry.EndWithCause(span, &rerr)

	return backend.New(ws).Publish(ctx, tag, registryPassword)
}

func (m *Shoppinglist) publishFrontend(ctx context.Context, ws *core.Workspace, tag string, registryPassword *core.Secret) (rerr error) {
	ctx, span := Tracer().Start(ctx, "publish-frontend")
	defer telemetry.EndWithCause(span, &rerr)

	return frontend.New(ws).Publish(ctx, tag, registryPassword)
}

func (m *Shoppinglist) deployBackend(
	ctx context.Context,
	tag string,
	kubectlFile *core.Secret,
	planningSiteURL string,
) (rerr error) {
	ctx, span := Tracer().Start(ctx, "deploy backend")
	defer telemetry.EndWithCause(span, &rerr)

	valuesYaml, err := makeBackendValuesYaml(tag, planningSiteURL)
	if err != nil {
		return err
	}

	_, err = helm.New().
		Chart(m.Backend.Directory("helm")).
		Package().
		WithKubeconfigSecret(kubectlFile).
		Install("backend", helm.HelmPackageInstallOpts{Namespace: "backend", Values: []*core.File{valuesYaml}, CreateNamespace: true}).
		Name(ctx)

	if err != nil {
		return err
	}

	return nil
}

func (m *Shoppinglist) deployFrontend(
	ctx context.Context,
	tag string,
	kubectlFile *core.Secret,
	backendURL string,
	shoppingSiteURL string,
) (rerr error) {
	ctx, span := Tracer().Start(ctx, "deploy frontend")
	defer telemetry.EndWithCause(span, &rerr)

	valuesYaml, err := makeFrontendValuesYaml(tag, backendURL, shoppingSiteURL)
	if err != nil {
		return err
	}

	_, err = helm.New().
		Chart(m.Frontend.Directory("helm")).
		Package().
		WithKubeconfigSecret(kubectlFile).
		Install("frontend", helm.HelmPackageInstallOpts{Namespace: "frontend", Values: []*core.File{valuesYaml}, CreateNamespace: true}).
		Name(ctx)

	if err != nil {
		return err
	}

	return nil
}

func makeBackendValuesYaml(tag, planningSiteURL string) (*core.File, error) {
	type Image struct {
		Tag string `yaml:"tag"`
	}
	type ValuesYaml struct {
		Image           Image  `yaml:"image"`
		PlanningSiteURL string `yaml:"planningSiteUrl"`
	}

	out, err := yaml.Marshal(ValuesYaml{Image: Image{Tag: tag}, PlanningSiteURL: planningSiteURL})
	if err != nil {
		return nil, err
	}

	return core.NewFile("values.yaml", string(out)), nil
}

func makeFrontendValuesYaml(tag, backendURL, shoppingSiteURL string) (*core.File, error) {
	type Image struct {
		Tag string `yaml:"tag"`
	}
	type ValuesYaml struct {
		Image           Image  `yaml:"image"`
		BackendURL      string `yaml:"backendUrl"`
		ShoppingSiteURL string `yaml:"shoppingSiteUrl"`
	}

	out, err := yaml.Marshal(ValuesYaml{Image: Image{Tag: tag}, BackendURL: backendURL, ShoppingSiteURL: shoppingSiteURL})
	if err != nil {
		return nil, err
	}

	return core.NewFile("values.yaml", string(out)), nil
}
