package main

import (
	"fmt"
	"log"
	"net/http"

	"github.com/Dumpioop/CVWO_assignment/backend/internal/router"
)

func main() {
	r := router.SetupRouter()
	fmt.Println("Listening on port 8000 at http://localhost:8000!")
	log.Fatal(http.ListenAndServe(":8000", r))
}