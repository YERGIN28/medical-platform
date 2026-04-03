package http

import (
	"appointment-service/internal/model"
	"appointment-service/internal/usecase"
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
)

// AppointmentHandler wires HTTP concerns to the use case layer.
type AppointmentHandler struct {
	uc usecase.AppointmentUseCase
}

// NewAppointmentHandler creates a handler bound to the given use case.
func NewAppointmentHandler(uc usecase.AppointmentUseCase) *AppointmentHandler {
	return &AppointmentHandler{uc: uc}
}

// RegisterRoutes attaches all appointment endpoints to the provided router group.
func (h *AppointmentHandler) RegisterRoutes(rg *gin.RouterGroup) {
	rg.POST("/appointments", h.CreateAppointment)
	rg.GET("/appointments/:id", h.GetAppointment)
	rg.GET("/appointments", h.ListAppointments)
	rg.PATCH("/appointments/:id/status", h.UpdateStatus)
}

type createAppointmentRequest struct {
	Title       string `json:"title"`
	Description string `json:"description"`
	DoctorID    string `json:"doctor_id"`
}

func (h *AppointmentHandler) CreateAppointment(c *gin.Context) {
	var req createAppointmentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body"})
		return
	}

	a := &model.Appointment{
		Title:       req.Title,
		Description: req.Description,
		DoctorID:    req.DoctorID,
	}

	if err := h.uc.CreateAppointment(a); err != nil {
		h.handleError(c, err)
		return
	}

	c.JSON(http.StatusCreated, a)
}

func (h *AppointmentHandler) GetAppointment(c *gin.Context) {
	id := c.Param("id")

	a, err := h.uc.GetAppointmentByID(id)
	if err != nil {
		h.handleError(c, err)
		return
	}

	c.JSON(http.StatusOK, a)
}

func (h *AppointmentHandler) ListAppointments(c *gin.Context) {
	appointments, err := h.uc.ListAppointments()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
		return
	}
	c.JSON(http.StatusOK, appointments)
}

type updateStatusRequest struct {
	Status model.Status `json:"status"`
}

func (h *AppointmentHandler) UpdateStatus(c *gin.Context) {
	id := c.Param("id")

	var req updateStatusRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body"})
		return
	}

	a, err := h.uc.UpdateStatus(id, req.Status)
	if err != nil {
		h.handleError(c, err)
		return
	}

	c.JSON(http.StatusOK, a)
}

// handleError maps domain errors to appropriate HTTP responses.
// All error-to-status mapping lives here so handlers stay thin.
func (h *AppointmentHandler) handleError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, usecase.ErrMissingTitle),
		errors.Is(err, usecase.ErrMissingDoctorID),
		errors.Is(err, usecase.ErrInvalidStatus),
		errors.Is(err, usecase.ErrForbiddenTransition):
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})

	case errors.Is(err, usecase.ErrNotFound):
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})

	case errors.Is(err, usecase.ErrDoctorNotFound):
		c.JSON(http.StatusUnprocessableEntity, gin.H{"error": "the referenced doctor does not exist"})

	case errors.Is(err, usecase.ErrDoctorServiceUnavailable):
		c.JSON(http.StatusServiceUnavailable, gin.H{
			"error": "the Doctor Service is currently unavailable; please try again later",
		})

	default:
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
	}
}
