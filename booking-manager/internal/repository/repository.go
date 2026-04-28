package repository

import (
	"booking-manager/internal/models"
	"context"
)

type Repository interface {
	Addlots(ctx context.Context, slot models.SoonSlot) error
	GetSoonSlots(ctx context.Context) ([]models.SoonSlot, error)
	GetState(ctx context.Context, reviewer string) (models.StudentState, error)
	GetUsers() ([]string, error)
	SaveProjects(projects []models.AvailableProject) error
	SaveRegistrations(projects []models.ActiveRegistration) error
	DeleteRegistrations() error
	DeleteProjects() error
}
