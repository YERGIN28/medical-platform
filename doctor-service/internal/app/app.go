package app

import (
	transporthttp "doctor-service/internal/transport/http"
	"doctor-service/internal/repository"
	"doctor-service/internal/usecase"

	"github.com/gin-gonic/gin"
)

// App holds the assembled application.
type App struct {
	router *gin.Engine
}

// New wires all layers together and returns a ready-to-run App.
func New() *App {
	repo := repository.NewInMemoryDoctorRepository()
	uc := usecase.NewDoctorUseCase(repo)
	handler := transporthttp.NewDoctorHandler(uc)

	router := gin.Default()
	v1 := router.Group("/")
	handler.RegisterRoutes(v1)

	return &App{router: router}
}

// Run starts the HTTP server on the given address.
func (a *App) Run(addr string) error {
	return a.router.Run(addr)
}
