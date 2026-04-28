package collector

import (
	"booking-manager/internal/models"
	"context"
)

type Collector interface {
	UpdateProjects(ctx context.Context, schoolLogin string) ([]models.AvailableProject, error)
	UpdateRegistrations(ctx context.Context, schoolLogin string) ([]models.ActiveRegistration, error)
}
