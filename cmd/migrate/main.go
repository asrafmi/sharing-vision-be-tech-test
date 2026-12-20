package main

import (
	"errors"
	"log"
	"os"
	"sharing-vision-be-tech-test/database"
	"sharing-vision-be-tech-test/internal/config"

	_ "github.com/go-sql-driver/mysql"
	"github.com/golang-migrate/migrate/v4"
	"github.com/golang-migrate/migrate/v4/database/mysql"
	_ "github.com/golang-migrate/migrate/v4/source/file"
)

func main() {
	cfg, err := config.LoadEnv()
	if err != nil {
		log.Fatal(err)
	}

	err = database.CreateDatabase(cfg.DB.DBName)
	if err != nil {
		log.Fatal(err)
	}

	db := database.GetConnection(cfg.DB)
	defer db.Close()
	log.Printf("successfully connected to database: %s", cfg.DB.DBName)

	driver, err := mysql.WithInstance(db, &mysql.Config{})
	if err != nil {
		log.Fatalf("failed to create MySQL driver: %v", err)
	}

	m, err := migrate.NewWithDatabaseInstance(
		"file://database/migrations",
		"mysql",
		driver,
	)
	if err != nil {
		log.Fatalf("failed to create migration instance: %v", err)
	}

	if len(os.Args) > 1 && os.Args[1] == "down" {
		err = m.Down()
	} else {
		err = m.Up()
	}

	if err != nil && !errors.Is(err, migrate.ErrNoChange) {
		log.Fatalf("migrations failed: %s", err)
	}

	log.Println("migration finished")
}
