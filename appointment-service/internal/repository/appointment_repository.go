package repository

import (
	"appointment-service/internal/model"
	"errors"
	"sync"

	"github.com/google/uuid"
)

// ErrNotFound is returned when an appointment cannot be found.
var ErrNotFound = errors.New("appointment not found")

// AppointmentRepository defines the persistence contract for appointments.
type AppointmentRepository interface {
	Create(a *model.Appointment) error
	FindByID(id string) (*model.Appointment, error)
	FindAll() ([]*model.Appointment, error)
	UpdateStatus(id string, status model.Status) (*model.Appointment, error)
}

type inMemoryAppointmentRepository struct {
	mu           sync.RWMutex
	appointments map[string]*model.Appointment
}

// NewInMemoryAppointmentRepository creates a new in-memory appointment repository.
func NewInMemoryAppointmentRepository() AppointmentRepository {
	return &inMemoryAppointmentRepository{
		appointments: make(map[string]*model.Appointment),
	}
}

func (r *inMemoryAppointmentRepository) Create(a *model.Appointment) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	a.ID = uuid.NewString()
	r.appointments[a.ID] = a
	return nil
}

func (r *inMemoryAppointmentRepository) FindByID(id string) (*model.Appointment, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	a, ok := r.appointments[id]
	if !ok {
		return nil, ErrNotFound
	}
	return a, nil
}

func (r *inMemoryAppointmentRepository) FindAll() ([]*model.Appointment, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	result := make([]*model.Appointment, 0, len(r.appointments))
	for _, a := range r.appointments {
		result = append(result, a)
	}
	return result, nil
}

func (r *inMemoryAppointmentRepository) UpdateStatus(id string, status model.Status) (*model.Appointment, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	a, ok := r.appointments[id]
	if !ok {
		return nil, ErrNotFound
	}
	a.Status = status
	return a, nil
}
