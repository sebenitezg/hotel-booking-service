package reservation

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	domain_reservation "github.com/sebenitezg/hotel-booking-service/internal/domain/reservation"
)


type ReservationPostgresRepository struct {
	db *sql.DB
}

func NewReservationPostgresRepository(db *sql.DB) *ReservationPostgresRepository {
	return &ReservationPostgresRepository{
		db: db,
	}
}

func (r *ReservationPostgresRepository) FindByID(id string) (*domain_reservation.Reservation, error) {
	ctx := context.Background()
	var res domain_reservation.Reservation
	err := r.db.QueryRowContext(ctx,
		`SELECT 
			id,
			created_at,
			updated_at,
			room_id,
			room_type_id,
			guest_id,
			check_in,
			check_out,
			status
        FROM 
			reservations WHERE id = $1`,
		id).Scan(
			&res.ID,
			&res.CreatedAt,
			&res.UpdatedAt,
			&res.RoomID,
			&res.RoomTypeID,
			&res.GuestID,
			&res.CheckIn,
			&res.CheckOut,
			&res.Status,)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, fmt.Errorf("reservation not found")
	}
	if err != nil {
		return nil, err
	}
	return &res, nil
}

func (r *ReservationPostgresRepository) Create(reservation *domain_reservation.Reservation) error {
	ctx := context.Background()
	_, err := r.db.ExecContext(ctx,
		`INSERT INTO reservations (
			id, created_at, updated_at, room_id, room_type_id, guest_id, check_in, check_out, status
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)`,
		reservation.ID,
		reservation.CreatedAt,
		reservation.UpdatedAt,
		reservation.RoomID,
		reservation.RoomTypeID,
		reservation.GuestID,
		reservation.CheckIn,
		reservation.CheckOut,
		reservation.Status)
	return err
}

func (r *ReservationPostgresRepository) Update(reservation *domain_reservation.Reservation) error {
	ctx := context.Background()
	_, err := r.db.ExecContext(ctx,
		`UPDATE reservations SET 
			updated_at = $1,
			room_id = $2, 
			room_type_id = $3, 
			guest_id = $4, 
			check_in = $5, 
			check_out = $6, 
			status = $7 
		WHERE id = $8`,
		reservation.UpdatedAt,
		reservation.RoomID,
		reservation.RoomTypeID,
		reservation.GuestID,
		reservation.CheckIn,
		reservation.CheckOut,
		reservation.Status,
		reservation.ID)
	return err
}
