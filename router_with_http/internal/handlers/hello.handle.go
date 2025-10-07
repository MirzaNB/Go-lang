package handlers

import (
	"log"
	"net/http"
)

func Handler(res http.ResponseWriter, req *http.Request) {
	log.Println("Hello World!")
	res.Write([]byte("Hello World!"))
}
