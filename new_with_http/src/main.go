package main

import (
	"log"
	"os"

	"net/http"

	"github.com/joho/godotenv"
)

func main() {

	mux := http.NewServeMux()

	err := godotenv.Load(".env.development")
	if err != nil {
		log.Fatalf("Error loading .env file: %s", err)
	}
	appPort := os.Getenv("APP_PORT")
	 
	handler := func(res http.ResponseWriter, req *http.Request) {
 	log.Println(res, "Marhaba Misterr Wick 🧘🏽🧘🏽🧘🏽") // Respond with "Hello, World!"
 	};

 	// Register the handler function with the default ServeMux
 	mux.HandleFunc("/", handler);

	log.Println("Starting server on port", appPort);
	
	http.ListenAndServe(":"+appPort, mux);
}

