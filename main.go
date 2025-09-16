package main

import (
	"log"
	"os"

	"go_final_project/pkg/db"
	"go_final_project/pkg/server"
)

const defaultPort = "7540"
const defaultDBFile = "scheduler.db"

func main() {
	port := os.Getenv("TODO_PORT")
	if port == "" {
		port = defaultPort
	}

	dbFile := os.Getenv("TODO_DBFILE")
	if dbFile == "" {
		dbFile = defaultDBFile
	}

	err := db.Init(dbFile)
	if err != nil {
		log.Fatal("Failed init database: ", err)
	}
	defer db.Close()

	srv := server.New("localhost", port)
	log.Printf("Starting server. Address: http://localhost:%s", port)

	if err := srv.Run(); err != nil {
		log.Fatal("Failed start server: ", err)
	}
}
