package database

import (
	"database/sql"
	"fmt"
	"log"
	"time"

	"sharing-vision-be-tech-test/internal/config"

	"github.com/go-sql-driver/mysql"
)

func GetConnection(cfg *mysql.Config) *sql.DB {
	db, err := sql.Open("mysql", cfg.FormatDSN())
	if err != nil {
		log.Fatalf("Failed to create database: %v", err)
	}

	db.SetMaxIdleConns(10)
	db.SetMaxOpenConns(50)
	db.SetConnMaxIdleTime(5 * time.Minute)
	db.SetConnMaxLifetime(1 * time.Hour)

	return db
}

func CreateDatabase(name string) error {
	cfg, err := config.LoadEnv()
	if err != nil {
		return err
	}

	dsn := fmt.Sprintf("%s:%s@%s(%s)/", cfg.DB.User, cfg.DB.Passwd, cfg.DB.Net, cfg.DB.Addr)
	db, err := sql.Open("mysql", dsn)
	if err != nil {
		return err
	}
	defer db.Close()

	_, err = db.Exec("CREATE DATABASE IF NOT EXISTS " + name)
	if err != nil {
		return err
	}

	return nil
}
