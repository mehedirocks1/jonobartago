package main

import (
	"database/sql"
	"fmt"
	"log"

	_ "github.com/lib/pq"
	"jonobarta/config"
)

func main() {
	cfg := config.LoadConfig()
	db, err := sql.Open("postgres", cfg.PostgresDSN())
	if err != nil {
		log.Fatalf("DB connect failed: %v", err)
	}
	defer db.Close()

	_, err = db.Exec(`TRUNCATE TABLE articles, categories, journalist_applications RESTART IDENTITY CASCADE;`)
	if err != nil {
		log.Fatalf("Truncate failed: %v", err)
	}

	fmt.Println("Successfully cleaned database! Articles, Categories, and Applications purged. Users preserved.")
}
