package roomtypeinventory

import (
	"database/sql/driver"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/gofrs/uuid/v5"
)

const (
	RoomAvailableStatus = "available"
	RoomReservedStatus  = "reserved"
)

type RoomIDs map[uuid.UUID]string

func (r RoomIDs) Value() (driver.Value, error) {
	return json.Marshal(r)
}

func (r *RoomIDs) Scan(value any) error {
	b, ok := value.([]byte)
	if !ok {
		return errors.New("type assertion to []byte failed")
	}

	return json.Unmarshal(b, &r)
}

type RoomTypeInventory struct {
	ID             uuid.UUID
	CreatedAt      time.Time
	UpdatedAt      time.Time
	HotelID        uuid.UUID
	RoomTypeID     uuid.UUID
	Date           time.Time
	TotalInventory int
	TotalReserved  int
	RoomIDs        RoomIDs
}

func NewRoomTypeInventory(
	hotelID, roomTypeID uuid.UUID,
	date time.Time,
) *RoomTypeInventory {
	now := time.Now().UTC()
	return &RoomTypeInventory{
		ID:             uuid.Must(uuid.NewV6()),
		CreatedAt:      now,
		UpdatedAt:      now,
		HotelID:        hotelID,
		RoomTypeID:     roomTypeID,
		Date:           date,
		TotalInventory: 4,
		TotalReserved:  0,
		RoomIDs: RoomIDs{
			uuid.FromStringOrNil("a6e49bea-2c9a-4079-8ece-6c415f7855e5"): RoomAvailableStatus,
			uuid.FromStringOrNil("60ac0b57-f23d-46fa-bdd6-2bbe48cc444d"): RoomAvailableStatus,
			uuid.FromStringOrNil("90c86f8f-664a-454c-8f85-a304bd59649c"): RoomAvailableStatus,
			uuid.FromStringOrNil("43d7951a-68a2-4efd-baa6-0ffc698a5805"): RoomAvailableStatus,
		},
	}
}

func (e *RoomTypeInventory) AddReservedRooms(roomIDs ...uuid.UUID) error {
	for _, id := range roomIDs {
		err := e.validateRoomStatus(id, RoomAvailableStatus)
		if err != nil {
			return err
		}
	}

	for _, id := range roomIDs {
		e.RoomIDs[id] = RoomReservedStatus
	}

	return nil
}

func (e *RoomTypeInventory) AddAvailableRooms(roomIDs ...uuid.UUID) error {
	for _, id := range roomIDs {
		err := e.validateRoomStatus(id, RoomReservedStatus)
		if err != nil {
			return err
		}
	}
	for _, id := range roomIDs {
		e.RoomIDs[id] = RoomAvailableStatus
	}

	return nil
}

func (e *RoomTypeInventory) validateRoomStatus(id uuid.UUID, status string) error {
	if _, ok := e.RoomIDs[id]; ok {
		return fmt.Errorf("room does not exist: %v", id)
	}
	if e.RoomIDs[id] == status {
		return fmt.Errorf("room mismatches with the status selection: %v", id)
	}
	return nil
}
