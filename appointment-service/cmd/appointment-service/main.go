package main

import (
	"appointment-service/internal/app"
	"log"
)

func main() {
	a := app.New()
	log.Println("Appointment Service starting on :8081")
	if err := a.Run(":8081"); err != nil {
		log.Fatalf("Appointment Service failed to start: %v", err)
	}
}
