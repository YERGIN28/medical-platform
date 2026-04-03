package usecase

import (
	"doctor-service/internal/model"
	"doctor-service/internal/repository"
	"errors"
	"strings"
)

// ErrMissingFullName is returned when full_name is blank.
var ErrMissingFullName = errors.New("full_name is required")

// ErrMissingEmail is returned when email is blank.
var ErrMissingEmail = errors.New("email is required")

// ErrEmailTaken re-exports the repository-level constraint as a use-case error.
var ErrEmailTaken = repository.ErrEmailTaken

// ErrNotFound re-exports the repository-level not-found error.
var ErrNotFound = repository.ErrNotFound

// DoctorUseCase describes all operations the delivery layer may invoke.
type DoctorUseCase interface {
	CreateDoctor(doctor *model.Doctor) error
	GetDoctorByID(id string) (*model.Doctor, error)
	ListDoctors() ([]*model.Doctor, error)
}

type doctorUseCase struct {
	repo repository.DoctorRepository
}

// NewDoctorUseCase constructs the use case with its required repository dependency.
func NewDoctorUseCase(repo repository.DoctorRepository) DoctorUseCase {
	return &doctorUseCase{repo: repo}
}

func (uc *doctorUseCase) CreateDoctor(doctor *model.Doctor) error {
	if strings.TrimSpace(doctor.FullName) == "" {
		return ErrMissingFullName
	}
	if strings.TrimSpace(doctor.Email) == "" {
		return ErrMissingEmail
	}
	return uc.repo.Create(doctor)
}

func (uc *doctorUseCase) GetDoctorByID(id string) (*model.Doctor, error) {
	return uc.repo.FindByID(id)
}

func (uc *doctorUseCase) ListDoctors() ([]*model.Doctor, error) {
	return uc.repo.FindAll()
}
