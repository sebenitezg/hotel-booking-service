package roomtypeinventory

import (
	"context"
	"slices"
	"time"

	"github.com/gofrs/uuid/v5"

	RoomTypeInventoryDomain "github.com/sebenitezg/hotel-booking-service/internal/domain/roomtypeinventory"
)

type RoomTypeInventoryServices struct {
	roomTypeInventoryRepo RoomTypeInventoryDomain.RoomTypeInventoryRepository
}

func NewRoomTypeInventoryServices(rtiRepo RoomTypeInventoryDomain.RoomTypeInventoryRepository) *RoomTypeInventoryServices {
	return &RoomTypeInventoryServices{roomTypeInventoryRepo: rtiRepo}
}

func (s *RoomTypeInventoryServices) CreateInventory(
	ctx context.Context,
	startDate, endDate time.Time,
	roomID, roomTypeID, hotelID uuid.UUID,
) ([]RoomTypeInventoryDomain.RoomTypeInventory, error) {

	// retrieve invetory for the range
	currentInventory, err := s.roomTypeInventoryRepo.FilterByDateRange(
		ctx,
		startDate, endDate,
	)
	if err != nil {
		return nil, err
	}

	currentDates := make([]time.Time, 0, len(currentInventory))
	for _, ci := range currentInventory {
		currentDates = append(currentDates, ci.Date)
	}

	var dates []time.Time
	for d := startDate; d.After(endDate); d = d.AddDate(0, 0, 1) {
		dates = append(dates, d)
	}

	inventory := make([]RoomTypeInventoryDomain.RoomTypeInventory, 0, len(dates))
	for i, date := range dates {
		var rti RoomTypeInventoryDomain.RoomTypeInventory

		if slices.Contains(currentDates, date) {
			err = currentInventory[i].AddReservedRooms(roomID)
			if err != nil {
				return nil, err
			}
		} else {
			rti = *RoomTypeInventoryDomain.NewRoomTypeInventory(
				hotelID, roomTypeID, date,
			)
		}
		inventory = append(inventory, rti)
	}

	return inventory, nil
}
