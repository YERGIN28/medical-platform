package http

import (
	"doctor-service/internal/model"
	"doctor-service/internal/usecase"
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
)

// DoctorHandler wires HTTP concerns to the use case layer.
type DoctorHandler struct {
	uc usecase.DoctorUseCase
}

// NewDoctorHandler creates a handler bound to the given use case.
func NewDoctorHandler(uc usecase.DoctorUseCase) *DoctorHandler {
	return &DoctorHandler{uc: uc}
}

// RegisterRoutes attaches all doctor endpoints to the provided router group.
func (h *DoctorHandler) RegisterRoutes(rg *gin.RouterGroup) {
	rg.POST("/doctors", h.CreateDoctor)
	rg.GET("/doctors/:id", h.GetDoctor)
	rg.GET("/doctors", h.ListDoctors)
}

type createDoctorRequest struct {
	FullName       string `json:"full_name"`
	Specialization string `json:"specialization"`
	Email          string `json:"email"`
}

func (h *DoctorHandler) CreateDoctor(c *gin.Context) {
	var req createDoctorRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body"})
		return
	}

	doctor := &model.Doctor{
		FullName:       req.FullName,
		Specialization: req.Specialization,
		Email:          req.Email,
	}

	if err := h.uc.CreateDoctor(doctor); err != nil {
		switch {
		case errors.Is(err, usecase.ErrMissingFullName),
			errors.Is(err, usecase.ErrMissingEmail):
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		case errors.Is(err, usecase.ErrEmailTaken):
			c.JSON(http.StatusConflict, gin.H{"error": err.Error()})
		default:
			c.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
		}
		return
	}

	c.JSON(http.StatusCreated, doctor)
}

func (h *DoctorHandler) GetDoctor(c *gin.Context) {
	id := c.Param("id")

	doctor, err := h.uc.GetDoctorByID(id)
	if err != nil {
		if errors.Is(err, usecase.ErrNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "doctor not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
		return
	}

	c.JSON(http.StatusOK, doctor)
}

func (h *DoctorHandler) ListDoctors(c *gin.Context) {
	doctors, err := h.uc.ListDoctors()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
		return
	}
	c.JSON(http.StatusOK, doctors)
}
