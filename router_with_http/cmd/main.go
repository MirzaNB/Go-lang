package main

import (
	"log"
	"net/http"
	"router_with_http/internal/routes"
)

func main(){
	
	appPort := ":8080"

	mux := routes.NewRouter();

	log.Println("Starting server on port", appPort);

	http.ListenAndServe(appPort, mux);

}
