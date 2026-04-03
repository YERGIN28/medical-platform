package repository

import (
	"doctor-service/internal/model"
	"errors"
	"sync"

	"github.com/google/uuid"
)

// ErrNotFound is returned when a doctor cannot be found.
var ErrNotFound = errors.New("doctor not found")

// ErrEmailTaken is returned when the email is already registered.
var ErrEmailTaken = errors.New("email already in use")

// DoctorRepository defines the persistence contract for doctors.
type DoctorRepository interface {
	Create(doctor *model.Doctor) error
	FindByID(id string) (*model.Doctor, error)
	FindAll() ([]*model.Doctor, error)
	EmailExists(email string) bool
}

// inMemoryDoctorRepository is a thread-safe in-memory store.
type inMemoryDoctorRepository struct {
	mu      sync.RWMutex
	doctors map[string]*model.Doctor
}

// NewInMemoryDoctorRepository creates a new in-memory doctor repository.
func NewInMemoryDoctorRepository() DoctorRepository {
	return &inMemoryDoctorRepository{
		doctors: make(map[string]*model.Doctor),
	}
}

func (r *inMemoryDoctorRepository) Create(doctor *model.Doctor) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	for _, d := range r.doctors {
		if d.Email == doctor.Email {
			return ErrEmailTaken
		}
	}

	doctor.ID = uuid.NewString()
	r.doctors[doctor.ID] = doctor
	return nil
}

func (r *inMemoryDoctorRepository) FindByID(id string) (*model.Doctor, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	doctor, ok := r.doctors[id]
	if !ok {
		return nil, ErrNotFound
	}
	return doctor, nil
}

func (r *inMemoryDoctorRepository) FindAll() ([]*model.Doctor, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	result := make([]*model.Doctor, 0, len(r.doctors))
	for _, d := range r.doctors {
		result = append(result, d)
	}
	return result, nil
}

func (r *inMemoryDoctorRepository) EmailExists(email string) bool {
	r.mu.RLock()
	defer r.mu.RUnlock()

	for _, d := range r.doctors {
		if d.Email == email {
			return true
		}
	}
	return false
}
