package main

import (
	"log"
	"os"

	"github.com/AUSogrin/learningTaskFinal/pkg/db"
	"github.com/AUSogrin/learningTaskFinal/pkg/server"
)

func main() {

	port := os.Getenv("TODO_PORT")
	if port == "" {
		port = "7540"
	}

	dbFile := os.Getenv("TODO_DBFILE")
	if dbFile == "" {
		dbFile = "scheduler.db"
	}
	if err := db.Init(dbFile); err != nil {
		log.Fatalf("Database initialization error: %v", err)
	}
	if err := server.Start(port); err != nil {
		log.Fatalf("Error when starting the server: %v", err)
	}

}
