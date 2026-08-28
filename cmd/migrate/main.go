package main

import (
	"database/sql"
	"log"
	"os"
	"strconv"

	_ "github.com/jackc/pgx/v5/stdlib"

	"github.com/golang-migrate/migrate/v4"
	"github.com/golang-migrate/migrate/v4/database/postgres"
	_ "github.com/golang-migrate/migrate/v4/source/file"

	"github.com/smartcraze/todo/internal/config"
)

func main() {
	cfg := config.MustLoad()

	db, err := sql.Open("pgx", cfg.DatabaseURL)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	driver, err := postgres.WithInstance(db, &postgres.Config{})
	if err != nil {
		log.Fatal(err)
	}

	m, err := migrate.NewWithDatabaseInstance(
		"file://migrations",
		"postgres",
		driver,
	)
	if err != nil {
		log.Fatal(err)
	}

	defer m.Close()

	if len(os.Args) < 2 {
		log.Fatal("migration command required: up, down, or force <version>")
	}

	switch os.Args[1] {
	case "up":
		err = m.Steps(1)

	case "down":
		err = m.Steps(-1)

	case "force":
		if len(os.Args) < 3 {
			log.Fatal("force command requires a migration version")
		}

		version, parseErr := strconv.Atoi(os.Args[2])
		if parseErr != nil {
			log.Fatalf("invalid migration version %q: %v", os.Args[2], parseErr)
		}

		err = m.Force(version)

	default:
		log.Fatalf("unknown migration command: %s", os.Args[1])
	}

	if err != nil && err != migrate.ErrNoChange {
		log.Fatal(err)
	}

	log.Println("Migration completed successfully")
}
