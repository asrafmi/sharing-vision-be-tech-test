package main

import (
	"log"
	"net/http"
	"sharing-vision-be-tech-test/database"
	"sharing-vision-be-tech-test/internal/article"
	"sharing-vision-be-tech-test/internal/config"
	"time"
)

func main() {
	cfg, err := config.LoadEnv()
	if err != nil {
		log.Fatal(err)
	}

	cfg.DB.MultiStatements = false

	db := database.GetConnection(cfg.DB)
	defer db.Close()
	if err := db.Ping(); err != nil {
		log.Fatalf("failed to connect database: %v", err)
	}

	mux := http.NewServeMux()
	article.NewHandler(db).Register(mux)

	srv := &http.Server{
		Addr:         ":" + cfg.App.Port,
		Handler:      mux,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
	}
	log.Printf("API is running on %s", srv.Addr)
	log.Fatal(srv.ListenAndServe())
}
