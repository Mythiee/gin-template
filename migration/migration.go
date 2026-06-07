package migration

import (
	"embed"
	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/mysql"
	_ "github.com/golang-migrate/migrate/v4/source/file"
	"github.com/golang-migrate/migrate/v4/source/iofs"
)

//go:embed migrations/*.sql
var migrations embed.FS

type Migrator struct {
	dbURL string
}

func New(url string) *Migrator {
	return &Migrator{
		dbURL: url,
	}
}

func (m *Migrator) Up() error {
	d, err := iofs.New(migrations, "migrations")
	if err != nil {
		return err
	}

	migration, err := migrate.NewWithSourceInstance(
		"iofs",
		d,
		m.dbURL,
	)
	if err != nil {
		return err
	}

	return migration.Up()
}

func (m *Migrator) Down() error {
	d, err := iofs.New(migrations, "migrations")
	if err != nil {
		return err
	}

	migration, err := migrate.NewWithSourceInstance(
		"iofs",
		d,
		m.dbURL,
	)
	if err != nil {
		return err
	}

	return migration.Down()
}

func (m *Migrator) Step(steps int) error {
	d, err := iofs.New(migrations, "migrations")
	if err != nil {
		return err
	}

	migration, err := migrate.NewWithSourceInstance(
		"iofs",
		d,
		m.dbURL,
	)
	if err != nil {
		return err
	}

	return migration.Steps(steps)
}
