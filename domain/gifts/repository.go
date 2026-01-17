package gifts

import (
	"context"
	"strings"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Repository interface {
	CreateGift(ctx context.Context, gift *GiftInput) (*uuid.UUID, error)
	GetGiftsList(ctx context.Context, limit int, page int, search string, sortBy string, sorting string) ([]Gift, error)
	GetGiftDetail(ctx context.Context, giftID uuid.UUID) (Gift, error)
	PatchGift(ctx context.Context, input *GiftPatchInput, id uuid.UUID) (*uuid.UUID, error)
	GetStockGiftByGiftID(ctx context.Context, giftID uuid.UUID) (GiftsStock, error)
	GetStockListByIDList(ctx context.Context, giftIDList []uuid.UUID) ([]GiftsStock, error)
	UpdateGift(ctx context.Context, gift *GiftInput, id uuid.UUID) (*uuid.UUID, error)
	UpdateStockGiftByGiftID(ctx context.Context, giftStock *uuid.UUID, stock int) error
	DeleteGift(ctx context.Context, id uuid.UUID) error
	CreateGiftRating(ctx context.Context, giftRating *GiftsRatingInput) (*uuid.UUID, error)
	CreateGiftStock(ctx context.Context, giftStock *GiftsStockInput) (*uuid.UUID, error)
	CreateGiftCode(ctx context.Context, giftCode *GiftsCodeInput) (*uuid.UUID, error)
	GetGiftCodeByGiftID(ctx context.Context, giftID uuid.UUID, code string) (GiftsCode, error)
	CreateGiftRedeemUser(ctx context.Context, giftRedeemUser *GiftsRedeemUserInput) (*uuid.UUID, error)
	CreateGiftRedeemUserBulk(ctx context.Context, giftRedeemUserBulk *[]GiftsRedeemUserInput) error
	GetRatingAggregateGiftByGiftID(ctx context.Context, giftID uuid.UUID) (float64, error)
	GetRatingAllGiftsAggregate(ctx context.Context) ([]*GetRatingAllGiftsAggregate, error)
	UpdateRatingInGift(ctx context.Context, giftID uuid.UUID, rating float64) error
	CreateGiftsHistoryBuy(ctx context.Context, giftsHistoryBuy *GiftsHistoryBuyInput) error
	GetGiftRedeemUserByGiftIDAndUserID(ctx context.Context, giftID uuid.UUID, userID uuid.UUID) (*GiftsRedeemUser, error)
	CreateGiftsHistoryBuyBulk(ctx context.Context, giftsHistoryBuyBulk *[]GiftsHistoryBuyInput) error
}

type repository struct {
	db *gorm.DB
}

func NewRepository(db *gorm.DB) Repository {
	return &repository{db: db}
}

func (r *repository) CreateGift(ctx context.Context, gift *GiftInput) (*uuid.UUID, error) {
	createdGift := NewGift(*gift)
	if err := r.db.WithContext(ctx).Create(createdGift).Error; err != nil {
		return nil, err
	}
	return &createdGift.ID, nil
}

func (r *repository) GetGiftsList(ctx context.Context, limit int, page int, search string, sortBy string, sorting string) ([]Gift, error) {
	var (
		gifts []Gift
		gorm  = r.db
	)
	if search != "" {
		gorm = gorm.Where("name LIKE ?", "%"+search+"%")
	}
	if sortBy == "" {
		sortBy = "latest"
	}
	if sorting == "" {
		sorting = "DESC"
	}
	sorting = strings.ToUpper(sorting)
	if sorting != "ASC" && sorting != "DESC" {
		sorting = "DESC"
	}
	switch sortBy {
	case "latest":
		gorm = gorm.Order("created_at " + sorting)

	case "rating":
		gorm = gorm.Order("rating " + sorting)

	default:
		gorm = gorm.Order("created_at DESC")
	}
	if err := gorm.Preload("GiftsStock").Preload("GiftsRating").Preload("GiftsCode").Limit(limit).Offset((page - 1) * limit).Find(&gifts).Error; err != nil {
		return nil, err
	}
	return gifts, nil
}
func (r *repository) GetGiftCodeByGiftID(ctx context.Context, giftID uuid.UUID, code string) (GiftsCode, error) {
	var giftCode GiftsCode
	if err := r.db.WithContext(ctx).Where("gift_id = ?", giftID).Where("code = ?", code).First(&giftCode).Error; err != nil {
		return GiftsCode{}, err
	}
	return giftCode, nil
}
func (r *repository) UpdateGift(ctx context.Context, gift *GiftInput, id uuid.UUID) (*uuid.UUID, error) {
	if err := r.db.WithContext(ctx).Model(&Gift{}).
		Where("id = ?", id).
		Select("name", "image_url", "price", "updated_at").
		Updates(map[string]interface{}{
			"name":       gift.Name,
			"image_url":  gift.ImageURL,
			"price":      gift.Price,
			"updated_at": time.Now(),
		}).
		Error; err != nil {
		return nil, err
	}
	return &id, nil
}

func (r *repository) DeleteGift(ctx context.Context, id uuid.UUID) error {
	return r.db.WithContext(ctx).Delete(&Gift{}, id).Error
}

func (r *repository) PatchGift(ctx context.Context, input *GiftPatchInput, id uuid.UUID) (*uuid.UUID, error) {
	if err := r.db.WithContext(ctx).Model(&Gift{}).
		Where("id = ?", id).
		Updates(input).
		Error; err != nil {
		return nil, err
	}
	return &id, nil
}

func (r *repository) GetGiftDetail(ctx context.Context, giftID uuid.UUID) (Gift, error) {
	var gift Gift
	if err := r.db.WithContext(ctx).First(&gift, giftID).Error; err != nil {
		return Gift{}, err
	}
	return gift, nil
}

func (r *repository) UpdateStockGiftByGiftID(ctx context.Context, giftStock *uuid.UUID, stock int) error {
	return r.db.WithContext(ctx).Model(&GiftsStock{}).Where("gift_id = ?", giftStock).Update("stock", stock).Error
}

func (r *repository) GetRatingAggregateGiftByGiftID(ctx context.Context, giftID uuid.UUID) (float64, error) {
	var ratingGift float64
	if err := r.db.WithContext(ctx).Raw("SELECT AVG(rating) as rating FROM gifts_rating WHERE gift_id = ?", giftID).Scan(&ratingGift).Error; err != nil {
		return 0, err
	}
	return ratingGift, nil
}

func (r *repository) GetRatingAllGiftsAggregate(ctx context.Context) ([]*GetRatingAllGiftsAggregate, error) {
	var ratingGifts []*GetRatingAllGiftsAggregate
	if err := r.db.WithContext(ctx).Raw("SELECT gift_id, AVG(rating) as rating FROM gifts_rating GROUP BY gift_id").Scan(&ratingGifts).Error; err != nil {
		return nil, err
	}
	return ratingGifts, nil
}

func (r *repository) GetStockGiftByGiftID(ctx context.Context, giftID uuid.UUID) (GiftsStock, error) {
	var stockGift GiftsStock
	if err := r.db.WithContext(ctx).Where("gift_id = ?", giftID).First(&stockGift).Error; err != nil {
		return GiftsStock{}, err
	}
	return stockGift, nil
}

func (r *repository) CreateGiftRating(ctx context.Context, giftRating *GiftsRatingInput) (*uuid.UUID, error) {
	createdGiftRating := NewGiftsRating(*giftRating)
	if err := r.db.WithContext(ctx).Create(createdGiftRating).Error; err != nil {
		return nil, err
	}
	return &createdGiftRating.ID, nil
}

func (r *repository) CreateGiftStock(ctx context.Context, giftStock *GiftsStockInput) (*uuid.UUID, error) {
	createdGiftStock := NewGiftsStock(*giftStock)
	if err := r.db.WithContext(ctx).Create(createdGiftStock).Error; err != nil {
		return nil, err
	}
	return &createdGiftStock.ID, nil
}

func (r *repository) CreateGiftCode(ctx context.Context, giftCode *GiftsCodeInput) (*uuid.UUID, error) {
	createdGiftCode := NewGiftsCode(*giftCode)
	if err := r.db.WithContext(ctx).Create(createdGiftCode).Error; err != nil {
		return nil, err
	}
	return &createdGiftCode.ID, nil
}

func (r *repository) CreateGiftRedeemUser(ctx context.Context, giftRedeemUser *GiftsRedeemUserInput) (*uuid.UUID, error) {
	createdGiftRedeemUser := NewGiftsRedeemUser(giftRedeemUser.GiftID, giftRedeemUser.UserID, giftRedeemUser.GiftCode)
	if err := r.db.WithContext(ctx).Create(createdGiftRedeemUser).Error; err != nil {
		return nil, err
	}
	return &createdGiftRedeemUser.ID, nil
}

func (r *repository) CreateGiftRedeemUserBulk(ctx context.Context, giftRedeemUserBulk *[]GiftsRedeemUserInput) error {
	var (
		giftRedeemUserList []GiftsRedeemUser
	)
	for _, giftRedeemUser := range *giftRedeemUserBulk {
		giftRedeemUserList = append(giftRedeemUserList, *NewGiftsRedeemUser(giftRedeemUser.GiftID, giftRedeemUser.UserID, giftRedeemUser.GiftCode))
	}
	return r.db.WithContext(ctx).Create(&giftRedeemUserList).Error
}

func (r *repository) UpdateRatingInGift(ctx context.Context, giftID uuid.UUID, rating float64) error {
	return r.db.WithContext(ctx).Model(&Gift{}).Where("id = ?", giftID).Update("rating", rating).Error
}

func (r *repository) CreateGiftsHistoryBuy(ctx context.Context, giftsHistoryBuy *GiftsHistoryBuyInput) error {
	createdGiftsHistoryBuy := NewGiftsHistoryBuy(giftsHistoryBuy.GiftID, giftsHistoryBuy.UserID, giftsHistoryBuy.TotalBuy)
	return r.db.WithContext(ctx).Create(createdGiftsHistoryBuy).Error
}

func (r *repository) CreateGiftsHistoryBuyBulk(ctx context.Context, giftsHistoryBuyBulk *[]GiftsHistoryBuyInput) error {
	var (
		giftsHistoryBuyList []GiftsHistoryBuy
	)
	for _, giftsHistoryBuy := range *giftsHistoryBuyBulk {
		giftsHistoryBuyList = append(giftsHistoryBuyList, *NewGiftsHistoryBuy(giftsHistoryBuy.GiftID, giftsHistoryBuy.UserID, giftsHistoryBuy.TotalBuy))
	}
	return r.db.WithContext(ctx).Create(&giftsHistoryBuyList).Error
}

func (r *repository) GetGiftRedeemUserByGiftIDAndUserID(ctx context.Context, giftID uuid.UUID, userID uuid.UUID) (*GiftsRedeemUser, error) {
	var giftRedeemUser GiftsRedeemUser
	if err := r.db.WithContext(ctx).Where("gift_id = ? AND user_id = ?", giftID, userID).First(&giftRedeemUser).Error; err != nil {
		return nil, err
	}
	return &giftRedeemUser, nil
}

func (r *repository) GetStockListByIDList(ctx context.Context, giftIDList []uuid.UUID) ([]GiftsStock, error) {
	var stockList []GiftsStock
	if err := r.db.WithContext(ctx).Where("gift_id IN (?)", giftIDList).Find(&stockList).Error; err != nil {
		return nil, err
	}
	return stockList, nil
}
