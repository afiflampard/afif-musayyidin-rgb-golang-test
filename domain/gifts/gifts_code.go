package gifts

import (
	"time"

	"github.com/google/uuid"
)

type GiftsCode struct {
	ID        uuid.UUID `gorm:"column:id;type:uuid;primarykey" json:"id"`
	GiftID    uuid.UUID `gorm:"column:gift_id;type:uuid;not null" json:"gift_id"`
	Code      string    `gorm:"column:code;type:varchar(255);not null" json:"code"`
	ExpiredAt time.Time `gorm:"column:expired_at;type:timestamp;not null" json:"expired_at"`
	CreatedAt time.Time `gorm:"column:created_at;type:timestamp;default:current_timestamp" json:"created_at"`
	UpdatedAt time.Time `gorm:"column:updated_at;type:timestamp;default:current_timestamp" json:"updated_at"`
}

type GiftsCodeInput struct {
	GiftID    uuid.UUID `json:"gift_id"`
	Code      string    `json:"code"`
	ExpiredAt time.Time `json:"expired_at"`
}

func (GiftsCode) TableName() string {
	return "gifts_code"
}

func NewGiftsCode(input GiftsCodeInput) *GiftsCode {
	return &GiftsCode{
		ID:        uuid.New(),
		GiftID:    input.GiftID,
		Code:      input.Code,
		ExpiredAt: input.ExpiredAt,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}
}
