package gifts

import (
	"time"

	"github.com/google/uuid"
)

type GiftsHistoryBuy struct {
	ID        uuid.UUID `gorm:"column:id;type:uuid;primarykey" json:"id"`
	UserID    uuid.UUID `gorm:"column:user_id;type:uuid;not null" json:"user_id"`
	GiftID    uuid.UUID `gorm:"column:gift_id;type:uuid;not null" json:"gift_id"`
	TotalBuy  int       `gorm:"column:total_buy;type:int;not null" json:"total_buy"`
	CreatedAt time.Time `gorm:"column:created_at;type:timestamp;default:current_timestamp" json:"created_at"`
	UpdatedAt time.Time `gorm:"column:updated_at;type:timestamp;default:current_timestamp" json:"updated_at"`
}

type GiftsHistoryBuyInput struct {
	UserID   uuid.UUID `json:"user_id"`
	GiftID   uuid.UUID `json:"gift_id"`
	TotalBuy int       `json:"total_buy"`
}

func (giftsHistoryBuy *GiftsHistoryBuy) TableName() string {
	return "gifts_history_buy"
}

func NewGiftsHistoryBuy(giftID uuid.UUID, userID uuid.UUID, totalBuy int) *GiftsHistoryBuy {
	return &GiftsHistoryBuy{
		ID:        uuid.New(),
		GiftID:    giftID,
		UserID:    userID,
		TotalBuy:  totalBuy,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}
}
