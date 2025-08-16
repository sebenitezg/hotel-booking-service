package roomtypeinventory

import (
	"context"
	"time"

	"github.com/gofrs/uuid/v5"
)

type RoomTypeInventoryRepository interface {
	SaveInventory(ctx context.Context, inventory []RoomTypeInventory) error
	UpdateInventory(ctx context.Context, inventory []RoomTypeInventory) error
	FilterByDateRange(ctx context.Context, startDate, endDate time.Time) ([]RoomTypeInventory, error)
	FilterByHotelID(ctx context.Context, hotelID uuid.UUID) ([]RoomTypeInventory, error)
}
