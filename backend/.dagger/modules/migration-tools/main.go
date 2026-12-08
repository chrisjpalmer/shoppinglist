package main

import (
	"context"
	"fmt"

	core "dagger.io/dagger/core"
)

const atlasVersion = "1.1.6"

type MigrationTools struct {
}

// MigrateDatabase - migrates the passed in database, to the provided schema and returns it
func (m *MigrationTools) MigrateDatabase(ctx context.Context, db *core.File, schemaSQL *core.File) *core.File {
	return migrate(db, schemaSQL).File("prev.db")
}

// CheckMigrationValid - checks whether a migration from the previous schema to the new schema succeeds.
func (m *MigrationTools) CheckMigrationValid(ctx context.Context, prevSchemaSQL *core.File, newSchemaSQL *core.File) error {
	prevdb := dbForSchema(prevSchemaSQL)

	_, err := migrate(prevdb, newSchemaSQL).Stdout(ctx)

	if err != nil {
		return fmt.Errorf("failed to migrate from previous to new schema: %w", err)
	}

	return nil
}

func migrate(prevdb, newsql *core.File) *core.Container {
	return core.NewContainer().
		From(fmt.Sprintf("arigaio/atlas:%s-extended-alpine", atlasVersion)).
		WithWorkdir("/app").
		WithFile("prev.db", prevdb).
		WithFile("new.sql", newsql).
		WithExec([]string{
			"schema", "apply",
			"--url", "sqlite:///app/prev.db",
			"--to", "file:///app/new.sql",
			"--dev-url", "sqlite://dev?mode=memory",
			"--auto-approve",
		}, core.ContainerWithExecOpts{UseEntrypoint: true})
}

// InstallMigrationTools - installs the migration tools into the specified container
func (m *MigrationTools) InstallMigrationTools(ctr *core.Container) *core.Container {
	entrypoint := core.NewCurrentModule().Source().File("entrypoint.sh")

	return ctr.
		WithExec([]string{"apk", "add", "curl"}).
		WithEnvVariable("ATLAS_VERSION", "v"+atlasVersion).
		WithExec([]string{"sh", "-c", "curl -sSf https://atlasgo.sh | sh"}).
		WithExec([]string{"apk", "del", "curl"}).
		WithFile("/migrations/entrypoint.sh", entrypoint, core.ContainerWithFileOpts{Permissions: 444})
}

// MountSchemaSQL - installs the migration sql into the expected location
func (m *MigrationTools) MountSchemaSQL(ctr *core.Container, schemaSQL *core.File) *core.Container {
	return ctr.WithFile("/migrations/to.sql", schemaSQL)
}

// reads a schema file into a sqlite database and returns the database file produced
func dbForSchema(schema *core.File) *core.File {
	return core.NewContainer().From("alpine/sqlite:3.51.2").
		WithFile("/app/schema.sql", schema).
		WithExec([]string{"/app/db.db", ".read /app/schema.sql"}, core.ContainerWithExecOpts{UseEntrypoint: true}).
		File("/app/db.db")
}
