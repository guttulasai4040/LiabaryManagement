package main

import (
	"log"
	"net/http"

	"github.com/joho/godotenv"

	"liabray-management-system/config"
	"liabray-management-system/routes"
)

func main() {


	// load .env file
	err := godotenv.Load()
	if err != nil {
		log.Println("No .env file found")
	}

	// connect database
	config.ConnectDB()

	// register routes
	r := routes.RegisterRoutes()

	log.Println("Server running on port 8080")

	err = http.ListenAndServe(":8080", r)
	if err != nil {
		log.Fatal(err)
	}
}
