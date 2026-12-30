package main

import (
	"fmt"
	"log"
	"net/http"

	"github.com/Dumpioop/CVWO_assignment/backend/internal/database"
	"github.com/Dumpioop/CVWO_assignment/backend/internal/router"
	"github.com/joho/godotenv"
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	// loads .env file
	// .env is only used in local development; in deployment the host sets these variables
	if err := godotenv.Load(); err != nil {
		log.Printf("load env file: %v", err)
	}

	// Connect opens a connection pool and checks that the database answers
	pool, err := database.Connect()
	if err != nil {
		return err
	}
	defer pool.Close()

	// Migrate creates the tables if they do not exist yet
	if err := database.Migrate(pool); err != nil {
		return err
	}

	r := router.SetupRouter()
	fmt.Println("Listening on port 8000 at http://localhost:8000!")
	return http.ListenAndServe(":8000", r)
}
