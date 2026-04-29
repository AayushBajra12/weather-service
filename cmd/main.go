package main

import (
	"log"
	"net/http"
	"weather-service/constants"
	"weather-service/handler"

	"github.com/gorilla/mux"
)

func main() {

	r := mux.NewRouter()
	r.HandleFunc("/{latitude},{longitude}", handler.GetWeather).Methods("GET")

	server := &http.Server{
		Addr:    constants.Port,
		Handler: r,
	}

	log.Println("Server started on port 8080")
	if err := server.ListenAndServe(); err != nil {
		log.Println("error while starting the server: ", err)
		panic(err)
	}

}
