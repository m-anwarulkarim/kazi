package logistics

import (
	"context"

	"github.com/google/uuid"
)

// logisticsService implements WorkingZoneService via delegation to workingZoneService helpers.

func (s *logisticsService) GetWorkingZone(ctx context.Context, driverID uuid.UUID) (*WorkingZoneResponse, error) {
	return (&workingZoneService{db: s.db}).GetWorkingZone(ctx, driverID)
}

func (s *logisticsService) SetWorkingZone(ctx context.Context, driverID uuid.UUID, req SetWorkingZoneRequest) (*WorkingZoneResponse, error) {
	return (&workingZoneService{db: s.db}).SetWorkingZone(ctx, driverID, req)
}

func (s *logisticsService) ClearWorkingZone(ctx context.Context, driverID uuid.UUID) error {
	return (&workingZoneService{db: s.db}).ClearWorkingZone(ctx, driverID)
}

func (s *logisticsService) SetLocationMode(ctx context.Context, driverID uuid.UUID, req SetLocationModeRequest) (*WorkingZoneResponse, error) {
	return (&workingZoneService{db: s.db}).SetLocationMode(ctx, driverID, req)
}

func (s *logisticsService) SetPharmacy247(ctx context.Context, driverID uuid.UUID, req SetPharmacy247Request) (*WorkingZoneResponse, error) {
	return (&workingZoneService{db: s.db}).SetPharmacy247(ctx, driverID, req)
}
