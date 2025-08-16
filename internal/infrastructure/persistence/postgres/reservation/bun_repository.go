package reservation

import (
	"context"

	"github.com/gofrs/uuid/v5"
	"github.com/uptrace/bun"

	DomainReservation "github.com/sebenitezg/hotel-booking-service/internal/domain/reservation"
)

type BunReservationRepository struct {
	db *bun.DB
}

func NewBunRepository(db *bun.DB) *BunReservationRepository {
	return &BunReservationRepository{db: db}
}

func (r *BunReservationRepository) FindByID(ctx context.Context, id uuid.UUID) (*DomainReservation.Reservation, error) {
	var reservation DomainReservation.Reservation
	err := r.db.NewSelect().
		Model(&reservation).
		Where("id = ?", id).
		Scan(ctx)
	if err != nil {
		return nil, err
	}
	return &reservation, nil
}

func (r *BunReservationRepository) Save(ctx context.Context, reservation *DomainReservation.Reservation) error {
	_, err := r.db.NewInsert().
		Model(reservation).
		Exec(ctx)
	return err
}

func (r *BunReservationRepository) Update(ctx context.Context, reservation *DomainReservation.Reservation) error {
	_, err := r.db.NewUpdate().
		Model(reservation).
		Where("id = ?", reservation.ID).
		Exec(ctx)
	return err
}
