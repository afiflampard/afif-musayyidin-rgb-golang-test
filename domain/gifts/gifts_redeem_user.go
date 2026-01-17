package gifts

import (
	"time"

	"github.com/google/uuid"
)

type GiftsRedeemUser struct {
	ID        uuid.UUID `gorm:"column:id;type:uuid;primarykey" json:"id"`
	GiftID    uuid.UUID `gorm:"column:gift_id;type:uuid;not null" json:"gift_id"`
	UserID    uuid.UUID `gorm:"column:user_id;type:uuid;not null" json:"user_id"`
	GiftCode  string    `gorm:"column:gift_code;type:varchar(255);not null" json:"gift_code"`
	CreatedAt time.Time `gorm:"column:created_at;type:timestamp;default:current_timestamp" json:"created_at"`
	UpdatedAt time.Time `gorm:"column:updated_at;type:timestamp;default:current_timestamp" json:"updated_at"`
}

type GiftsRedeemUserInput struct {
	GiftID   uuid.UUID `json:"gift_id"`
	UserID   uuid.UUID `json:"user_id,omitempty"`
	GiftCode string    `json:"gift_code"`
}

func (GiftsRedeemUser) TableName() string {
	return "gifts_redeem_user"
}

func NewGiftsRedeemUser(giftID uuid.UUID, userID uuid.UUID, giftCode string) *GiftsRedeemUser {
	return &GiftsRedeemUser{
		ID:        uuid.New(),
		GiftID:    giftID,
		UserID:    userID,
		GiftCode:  giftCode,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}
}
