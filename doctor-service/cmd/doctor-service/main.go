package main

import (
	"doctor-service/internal/app"
	"log"
)

func main() {
	a := app.New()
	log.Println("Doctor Service starting on :8080")
	if err := a.Run(":8080"); err != nil {
		log.Fatalf("Doctor Service failed to start: %v", err)
	}
}
