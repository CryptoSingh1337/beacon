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
	down := flag.Bool("down", false, "Roll back every migration")
	steps := flag.Int("steps", 0, "Apply this many migrations, or roll back this many when negative")
	force := flag.Int("force", 0, "Mark the database as at this version and clear its dirty state, without running migrations")
	path := flag.String("path", "file://migrations", "Migration Path")
	databaseUrl := flag.String("database_url", os.Getenv("DATABASE_URL"), "Database URL")
	flag.Parse()

	set := map[string]bool{}
	flag.Visit(func(f *flag.Flag) { set[f.Name] = true })
	args := []any{"down", *down, "path", *path}
	if set["steps"] {
		args = append(args, "steps", *steps)
	}
	if set["force"] {
		args = append(args, "force", *force)
	}
	slog.Info("Migration configuration", args...)
	if *databaseUrl == "" {
		util.MustFatal(errors.New("database url required"))
	}
	modes := 0
	for _, chosen := range []bool{*down, set["steps"], set["force"]} {
		if chosen {
			modes++
		}
	}
	if modes > 1 {
		util.MustFatal(errors.New("use only one of -down, -steps and -force"))
	}
	if set["steps"] && *steps == 0 {
		util.MustFatal(errors.New("-steps can't be 0"))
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
	switch {
	case set["force"]:
		err = m.Force(*force)
	case set["steps"]:
		err = m.Steps(*steps)
	case *down:
		err = m.Down()
	default:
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
