package main

import (
	"log"
	"os"

	"net/http"

	"github.com/joho/godotenv"
)

func main() {
	// router := gin.Default()
	err := godotenv.Load(".env.development")
	if err != nil {
		log.Fatalf("Error loading .env file: %s", err)
	}
	appPort := os.Getenv("APP_PORT")
	// Setup all routes
	// routes.SetupRoutes(router)

	// router.Run("localhost:" + appPort)

	log.Fatal(http.ListenAndServe(":"+appPort, nil))
}
