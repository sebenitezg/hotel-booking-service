package roomtypeinventory

import (
	"context"
	"time"

	"github.com/gofrs/uuid/v5"
	"github.com/uptrace/bun"

	RoomTypeInventoryDomain "github.com/sebenitezg/hotel-booking-service/internal/domain/roomtypeinventory"
)

type BunRepository struct {
	db *bun.DB
}

func NewBunRepository(db *bun.DB) *BunRepository {
	return &BunRepository{db: db}
}

func (r *BunRepository) SaveInventory(ctx context.Context, inventory []RoomTypeInventoryDomain.RoomTypeInventory) error {
	_, err := r.db.NewInsert().Model(&inventory).Exec(ctx)
	return err
}

func (r *BunRepository) UpdateInventory(ctx context.Context, inventory []RoomTypeInventoryDomain.RoomTypeInventory) error {
	_, err := r.db.NewUpdate().Model(&inventory).Exec(ctx)
	return err
}

func (r *BunRepository) FilterByDateRange(ctx context.Context, startDate, endDate time.Time) ([]RoomTypeInventoryDomain.RoomTypeInventory, error) {
	var inventory []RoomTypeInventoryDomain.RoomTypeInventory
	err := r.db.NewSelect().
		Model(&inventory).
		Where("date >= ? AND date <= ?", startDate, endDate).
		Scan(ctx)
	if err != nil {
		return nil, err
	}
	return inventory, nil
}

func (r *BunRepository) FilterByHotelID(ctx context.Context, hotelID uuid.UUID) ([]RoomTypeInventoryDomain.RoomTypeInventory, error) {
	var inventory []RoomTypeInventoryDomain.RoomTypeInventory
	err := r.db.NewSelect().
		Model(&inventory).
		Where("hotel_id = ?", hotelID).
		Scan(ctx)
	if err != nil {
		return nil, err
	}
	return inventory, nil
}
