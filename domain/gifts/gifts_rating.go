package gifts

import (
	"time"

	"github.com/google/uuid"
)

type GiftsRating struct {
	ID        uuid.UUID `gorm:"column:id;type:uuid;primarykey" json:"id"`
	GiftID    uuid.UUID `gorm:"column:gift_id;type:uuid;not null" json:"gift_id"`
	UserID    uuid.UUID `gorm:"column:user_id;type:uuid;not null" json:"user_id"`
	Rating    float64   `gorm:"column:rating;type:int;not null" json:"rating"`
	CreatedAt time.Time `gorm:"column:created_at;type:timestamp;default:current_timestamp" json:"created_at"`
	UpdatedAt time.Time `gorm:"column:updated_at;type:timestamp;default:current_timestamp" json:"updated_at"`
}

type GiftsRatingInput struct {
	GiftID uuid.UUID `json:"gift_id"`
	UserID uuid.UUID `json:"user_id"`
	Rating float64   `json:"rating"`
}

type GetRatingAllGiftsAggregate struct {
	GiftID uuid.UUID `json:"gift_id"`
	Rating float64   `json:"rating"`
}

func (GiftsRating) TableName() string {
	return "gifts_rating"
}

func NewGiftsRating(input GiftsRatingInput) *GiftsRating {
	return &GiftsRating{
		ID:        uuid.New(),
		GiftID:    input.GiftID,
		UserID:    input.UserID,
		Rating:    input.Rating,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}
}
