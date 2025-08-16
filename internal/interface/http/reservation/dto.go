package reservation

import (
	"time"

	"github.com/gofrs/uuid/v5"

	DomainReservation "github.com/sebenitezg/hotel-booking-service/internal/domain/reservation"
	"github.com/sebenitezg/hotel-booking-service/pkg/libs/datatypes"
)

type ReservationDTO struct {
	ID        uuid.UUID `json:"id"`
	RoomID    uuid.UUID `json:"room_id"`
	GuestID   uuid.UUID `json:"guest_id"`
	StartDate string    `json:"start_date"`
	EndDate   string    `json:"end_date"`
	Status    string    `json:"status"`
}

type CreateReservationDTO struct {
	RoomID     uuid.UUID      `json:"room_id" binding:"required"`
	RoomTypeID uuid.UUID      `json:"room_type_id" binding:"required"`
	GuestID    uuid.UUID      `json:"guest_id" binding:"required"`
	StartDate  datatypes.Date `json:"start_date" binding:"required,datetime=2006-01-02"`
	EndDate    datatypes.Date `json:"end_date" binding:"required,datetime=2006-01-02"`
}

func ToReservationDTO(reservation *DomainReservation.Reservation) *ReservationDTO {
	return &ReservationDTO{
		ID:        reservation.ID,
		RoomID:    reservation.RoomID,
		GuestID:   reservation.GuestID,
		StartDate: reservation.StartDate.Format(time.DateOnly),
		EndDate:   reservation.EndDate.Format(time.DateOnly),
		Status:    reservation.Status,
	}
}
