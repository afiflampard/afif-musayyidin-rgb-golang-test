package gifts

import (
	"time"

	"github.com/google/uuid"
)

type GiftsStock struct {
	ID        uuid.UUID `gorm:"column:id;type:uuid;primarykey" json:"id"`
	GiftID    uuid.UUID `gorm:"column:gift_id;type:uuid;not null" json:"gift_id"`
	Stock     int       `gorm:"column:stock;type:int;not null" json:"stock"`
	CreatedAt time.Time `gorm:"column:created_at;type:timestamp;default:current_timestamp" json:"created_at"`
	UpdatedAt time.Time `gorm:"column:updated_at;type:timestamp;default:current_timestamp" json:"updated_at"`
}

type GiftsStockInput struct {
	GiftID uuid.UUID `json:"gift_id"`
	Stock  int       `json:"stock"`
}

type GiftsStockBuy struct {
	GiftID   uuid.UUID `json:"gift_id"`
	UserID   uuid.UUID `json:"user_id"`
	TotalBuy int       `json:"total_buy"`
}

func (GiftsStock) TableName() string {
	return "gifts_stock"
}

func NewGiftsStock(input GiftsStockInput) *GiftsStock {
	return &GiftsStock{
		ID:        uuid.New(),
		GiftID:    input.GiftID,
		Stock:     input.Stock,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}
}
