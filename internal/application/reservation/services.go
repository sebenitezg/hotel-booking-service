package reservation

import (
	"context"

	"github.com/gofrs/uuid/v5"
	DomainReservation "github.com/sebenitezg/hotel-booking-service/internal/domain/reservation"
)

type ReservationService struct {
	repo DomainReservation.ReservationRepository
}

func NewReservationService(repo DomainReservation.ReservationRepository) *ReservationService {
	return &ReservationService{
		repo: repo,
	}
}

func (s *ReservationService) CreateReservation(ctx context.Context, reservation *DomainReservation.Reservation) error {
	return s.repo.Save(ctx, reservation)
}

func (s *ReservationService) GetReservationByID(ctx context.Context, id uuid.UUID) (*DomainReservation.Reservation, error) {
	return s.repo.FindByID(ctx, id)
}

func (s *ReservationService) UpdateReservation(ctx context.Context, reservation *DomainReservation.Reservation) error {
	if err := reservation.UpdateStatus(reservation.Status); err != nil {
		return err
	}
	return s.repo.Update(ctx, reservation)
}
