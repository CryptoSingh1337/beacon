package main

import (
	"errors"
	"flag"
	"fmt"
	"log/slog"
	"os"

	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/util"
	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/postgres"
	_ "github.com/golang-migrate/migrate/v4/source/file"
)

func main() {
	down := flag.Bool("down", false, "Run down migration")
	path := flag.String("path", "file://migrations", "Migration Path")
	databaseUrl := flag.String("database_url", os.Getenv("DATABASE_URL"), "Database URL")
	flag.Parse()

	slog.Info("Migration configuration",
		"down", *down,
		"path", *path,
	)
	if *databaseUrl == "" {
		util.MustFatal(errors.New("database url required"))
	}

	m, err := migrate.New(*path, *databaseUrl)
	if err != nil {
		util.MustFatal(fmt.Errorf("migrate: %w", err))
	}
	defer func() {
		sourceErr, databaseErr := m.Close()
		if sourceErr != nil {
			slog.Error("closing migration source", "err", sourceErr)
		}
		if databaseErr != nil {
			slog.Error("closing migration database", "err", databaseErr)
		}
	}()
	if *down {
		err = m.Down()
	} else {
		err = m.Up()
	}
	if err != nil && !errors.Is(err, migrate.ErrNoChange) {
		util.MustFatal(fmt.Errorf("run migrations: %w", err))
	}
	version, dirty, err := m.Version()
	if err != nil {
		if errors.Is(err, migrate.ErrNilVersion) {
			slog.Info("No migrations have been applied")
			return
		}
		util.MustFatal(fmt.Errorf("get migration version: %w", err))
	}
	slog.Info("Migrations completed",
		"version", version,
		"dirty", dirty,
	)
}
