package routes

import (
	"net/http"
	"log"

	"router_with_http/internal/routes/user_routes"
)

func NewRouter() *http.ServeMux {
	mux := http.NewServeMux()
	
	handler := func(w http.ResponseWriter, r *http.Request) {
		log.Println("Base Url: localhost")
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"backend":"backend is running successfully!"}`))
	}
	
	versionHandler := func(w http.ResponseWriter, r *http.Request) {
		log.Println("v1.0")
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"app_version":"v1"}`))
	}
	
	mux.HandleFunc("/", handler)
	mux.HandleFunc("/v1", versionHandler)
	mux.HandleFunc("/v1/", versionHandler)
	mux.HandleFunc("/v1/users/", user_routes.UserRoutesHandler)
	
	return mux
}
