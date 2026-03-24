package main

import (
	"log"
	"net/http"

	"book-library-api/database"
	"book-library-api/routes"
)

func main() {

	

	database.ConnectDB()

	r := routes.RegisterRoutes()

	log.Println("Server running on port 8080")

	http.ListenAndServe(":8080", r)
}