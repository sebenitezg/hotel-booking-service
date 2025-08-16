package reservation

import (
	"fmt"
	"slices"
	"time"

	"github.com/gofrs/uuid/v5"
	"github.com/uptrace/bun"
)

const (
	ReservationStatusPending    = "pending"
	ReservationStatusConfirmed  = "confirmed"
	ReservationStatusCancelled  = "cancelled"
	ReservationStatusCheckedIn  = "checked_in"
	ReservationStatusCheckedOut = "checked_out"
)

var statusesTransition = map[string][]string{
	ReservationStatusPending:    {ReservationStatusConfirmed, ReservationStatusCancelled},
	ReservationStatusConfirmed:  {ReservationStatusCheckedIn, ReservationStatusCancelled},
	ReservationStatusCheckedIn:  {ReservationStatusCheckedOut, ReservationStatusCancelled},
	ReservationStatusCheckedOut: {},
	ReservationStatusCancelled:  {},
}

type Reservation struct {
	bun.BaseModel `bun:"table:reservations"`
	ID            uuid.UUID `bun:"id"`
	CreatedAt     time.Time `bun:"created_at"`
	UpdatedAt     time.Time `bun:"updated_at"`
	RoomID        uuid.UUID `bun:"room_id"`
	RoomTypeID    uuid.UUID `bun:"room_type_id"`
	GuestID       uuid.UUID `bun:"guest_id"`
	StartDate     time.Time `bun:"start_date"`
	EndDate       time.Time `bun:"end_date"`
	CheckIn       time.Time `bun:"check_in"`
	CheckOut      time.Time `bun:"check_out"`
	Status        string    `bun:"status"`
}

func NewReservation(roomID, roomTypeID, guestID uuid.UUID, startDate, endDate time.Time) *Reservation {
	now := time.Now()
	return &Reservation{
		ID:         uuid.Must(uuid.NewV6()),
		CreatedAt:  now,
		UpdatedAt:  now,
		RoomID:     roomID,
		RoomTypeID: roomTypeID,
		GuestID:    guestID,
		StartDate:  startDate,
		EndDate:    endDate,
		Status:     "pending",
	}
}

func (r *Reservation) UpdateStatus(status string) error {
	if _, ok := statusesTransition[r.Status]; !ok {
		return fmt.Errorf("invalid status transition from %s to %s", r.Status, status)
	}
	if !slices.Contains(statusesTransition[r.Status], status) {
		return fmt.Errorf("invalid status transition from %s to %s", r.Status, status)
	}

	r.Status = status

	r.UpdatedAt = time.Now()

	return nil
}
