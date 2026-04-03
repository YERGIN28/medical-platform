package app

import (
	"appointment-service/internal/client"
	"appointment-service/internal/repository"
	transporthttp "appointment-service/internal/transport/http"
	"appointment-service/internal/usecase"
	"os"

	"github.com/gin-gonic/gin"
)

// App holds the assembled application.
type App struct {
	router *gin.Engine
}

// New wires all layers together and returns a ready-to-run App.
// The Doctor Service base URL is read from the DOCTOR_SERVICE_URL environment
// variable, defaulting to http://localhost:8080 for local development.
func New() *App {
	doctorServiceURL := os.Getenv("DOCTOR_SERVICE_URL")
	if doctorServiceURL == "" {
		doctorServiceURL = "http://localhost:8080"
	}

	repo := repository.NewInMemoryAppointmentRepository()
	dc := client.NewHTTPDoctorClient(doctorServiceURL)
	uc := usecase.NewAppointmentUseCase(repo, dc)
	handler := transporthttp.NewAppointmentHandler(uc)

	router := gin.Default()
	v1 := router.Group("/")
	handler.RegisterRoutes(v1)

	return &App{router: router}
}

// Run starts the HTTP server on the given address.
func (a *App) Run(addr string) error {
	return a.router.Run(addr)
}
