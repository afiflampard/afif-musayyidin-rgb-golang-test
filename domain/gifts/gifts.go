package gifts

import (
	"time"

	"github.com/google/uuid"
)

type Gift struct {
	ID              uuid.UUID         `gorm:"column:id;type:uuid;primarykey" json:"id"`
	Name            string            `gorm:"column:name;type:varchar(255);not null" json:"name"`
	ImageURL        string            `gorm:"column:image_url;type:varchar(255);not null" json:"image_url"`
	Price           int               `gorm:"column:price;type:int;not null" json:"price"`
	Rating          float64           `gorm:"column:rating;type:float;not null" json:"rating"`
	CreatedAt       time.Time         `gorm:"column:created_at;type:timestamp;default:current_timestamp" json:"created_at"`
	UpdatedAt       time.Time         `gorm:"column:updated_at;type:timestamp;default:current_timestamp" json:"updated_at"`
	GiftsStock      GiftsStock        `gorm:"foreignKey:GiftID" json:"gifts_stock"`
	GiftsCode       []GiftsCode       `gorm:"foreignKey:GiftID" json:"gifts_code"`
	GiftsRating     []GiftsRating     `gorm:"foreignKey:GiftID" json:"gifts_rating"`
	GiftsRedeemUser []GiftsRedeemUser `gorm:"foreignKey:GiftID" json:"gifts_redeem_user"`
}

type GiftDetail struct {
	Gift
	Rating float64 `json:"rating"`
}

type GiftInput struct {
	Name     string `json:"name"`
	ImageURL string `json:"image_url"`
	Price    int    `json:"price"`
}

type GiftPatchInput struct {
	Name     *string `json:"name"`
	ImageURL *string `json:"image_url"`
	Price    *int    `json:"price"`
}

func (Gift) TableName() string {
	return "gifts"
}

func NewGift(input GiftInput) *Gift {
	return &Gift{
		ID:        uuid.New(),
		Name:      input.Name,
		ImageURL:  input.ImageURL,
		Price:     input.Price,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}
}
