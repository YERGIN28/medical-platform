package usecase

import (
	"appointment-service/internal/client"
	"appointment-service/internal/model"
	"appointment-service/internal/repository"
	"errors"
	"strings"
	"time"
)

// Sentinel errors exposed to the delivery layer.
var (
	ErrMissingTitle           = errors.New("title is required")
	ErrMissingDoctorID        = errors.New("doctor_id is required")
	ErrInvalidStatus          = errors.New("status must be one of: new, in_progress, done")
	ErrForbiddenTransition    = errors.New("cannot transition status from done back to new")
	ErrNotFound               = repository.ErrNotFound
	ErrDoctorNotFound         = client.ErrDoctorNotFound
	ErrDoctorServiceUnavailable = client.ErrDoctorServiceUnavailable
)

// AppointmentUseCase describes all operations available to the delivery layer.
type AppointmentUseCase interface {
	CreateAppointment(a *model.Appointment) error
	GetAppointmentByID(id string) (*model.Appointment, error)
	ListAppointments() ([]*model.Appointment, error)
	UpdateStatus(id string, status model.Status) (*model.Appointment, error)
}

type appointmentUseCase struct {
	repo         repository.AppointmentRepository
	doctorClient client.DoctorClient
}

// NewAppointmentUseCase wires the use case with its dependencies.
func NewAppointmentUseCase(repo repository.AppointmentRepository, dc client.DoctorClient) AppointmentUseCase {
	return &appointmentUseCase{repo: repo, doctorClient: dc}
}

func (uc *appointmentUseCase) CreateAppointment(a *model.Appointment) error {
	if strings.TrimSpace(a.Title) == "" {
		return ErrMissingTitle
	}
	if strings.TrimSpace(a.DoctorID) == "" {
		return ErrMissingDoctorID
	}

	// Validate that the referenced doctor exists. If the Doctor Service is
	// unreachable we fail fast and surface a descriptive error to the caller.
	if err := uc.doctorClient.DoctorExists(a.DoctorID); err != nil {
		return err
	}

	a.Status = model.StatusNew
	now := time.Now().UTC()
	a.CreatedAt = now
	a.UpdatedAt = now
	return uc.repo.Create(a)
}

func (uc *appointmentUseCase) GetAppointmentByID(id string) (*model.Appointment, error) {
	return uc.repo.FindByID(id)
}

func (uc *appointmentUseCase) ListAppointments() ([]*model.Appointment, error) {
	return uc.repo.FindAll()
}

func (uc *appointmentUseCase) UpdateStatus(id string, status model.Status) (*model.Appointment, error) {
	if !status.IsValid() {
		return nil, ErrInvalidStatus
	}

	current, err := uc.repo.FindByID(id)
	if err != nil {
		return nil, err
	}

	// Business rule: done → new transition is forbidden.
	if current.Status == model.StatusDone && status == model.StatusNew {
		return nil, ErrForbiddenTransition
	}

	return uc.repo.UpdateStatus(id, status)
}
