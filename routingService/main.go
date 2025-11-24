package main

import (
	"log"
	"net/http"
	"os"
	core "routing/Core"
)

func main() {
	http.HandleFunc("/", core.GatewayHandler)

	log.Println("Info:Starting the API Handler...")
	if err := http.ListenAndServe(":8080", nil); err != nil {
		log.Println("Error:Unable to Start the API Handler")
		os.Exit(1)
	}
}
