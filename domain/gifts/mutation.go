package gifts

import (
	"context"
	"math"

	"github.com/google/uuid"
)

type GiftMutation interface {
	CreateGift(ctx context.Context, gift *GiftInput) (*uuid.UUID, error)
	GetGiftsList(ctx context.Context, limit int, page int, search string, sortBy, sorting string) ([]Gift, error)
	GetGiftDetail(ctx context.Context, giftID uuid.UUID) (Gift, error)
	GetStockGiftByGiftID(ctx context.Context, giftID uuid.UUID) (GiftsStock, error)
	UpdateStockGiftByGiftID(ctx context.Context, giftStock *uuid.UUID, stock int) error
	CreateGiftRating(ctx context.Context, giftRating *GiftsRatingInput) (*uuid.UUID, error)
	CreateGiftStock(ctx context.Context, giftStock *GiftsStockInput) (*uuid.UUID, error)
	CreateGiftCode(ctx context.Context, giftCode *GiftsCodeInput) (*uuid.UUID, error)
	CreateGiftRedeemUser(ctx context.Context, giftRedeemUser *GiftsRedeemUserInput) (*uuid.UUID, error)
	GetRatingAggregateGiftByGiftID(ctx context.Context, giftID uuid.UUID) (GiftDetail, error)
	GetRatingAllGiftsAggregate(ctx context.Context) ([]*GetRatingAllGiftsAggregate, error)
	CreateBuyTransaction(ctx context.Context, buyTransaction *GiftsStockBuy) error
	UpdateGiftPatch(ctx context.Context, gift *GiftPatchInput, id uuid.UUID) (*uuid.UUID, error)
	UpdateGift(ctx context.Context, gift *GiftInput, id uuid.UUID) (*uuid.UUID, error)
	DeleteGift(ctx context.Context, id uuid.UUID) error
	CreateGiftRedeemUserBulk(ctx context.Context, giftRedeemUserBulk *[]GiftsRedeemUserInput, userID uuid.UUID) error
}

type giftMutation struct {
	repo Repository
}

func NewGiftMutation(repo Repository) GiftMutation {
	return &giftMutation{repo: repo}
}

func (m *giftMutation) CreateGift(ctx context.Context, gift *GiftInput) (*uuid.UUID, error) {
	return m.repo.CreateGift(ctx, gift)
}

func (m *giftMutation) GetGiftsList(ctx context.Context, limit int, page int, search string, sortBy, sorting string) ([]Gift, error) {
	if limit == 0 {
		limit = 10
	}
	if page == 0 {
		page = 1
	}
	giftList, err := m.repo.GetGiftsList(ctx, limit, page, search, sortBy, sorting)
	if err != nil {
		return nil, err
	}
	return giftList, nil
}

func (m *giftMutation) GetGiftDetail(ctx context.Context, giftID uuid.UUID) (Gift, error) {
	return m.repo.GetGiftDetail(ctx, giftID)
}

func (m *giftMutation) GetStockGiftByGiftID(ctx context.Context, giftID uuid.UUID) (GiftsStock, error) {
	return m.repo.GetStockGiftByGiftID(ctx, giftID)
}

func (m *giftMutation) UpdateStockGiftByGiftID(ctx context.Context, giftStock *uuid.UUID, stock int) error {
	return m.repo.UpdateStockGiftByGiftID(ctx, giftStock, stock)
}

func (m *giftMutation) CreateGiftRating(ctx context.Context, giftRating *GiftsRatingInput) (*uuid.UUID, error) {
	createGiftRatingID, err := m.repo.CreateGiftRating(ctx, giftRating)
	if err != nil {
		return nil, err
	}
	getGiftRating, err := m.repo.GetRatingAggregateGiftByGiftID(ctx, giftRating.GiftID)
	if err != nil {
		return nil, err
	}
	err = m.repo.UpdateRatingInGift(ctx, giftRating.GiftID, getGiftRating)
	if err != nil {
		return nil, err
	}
	return createGiftRatingID, nil
}

func (m *giftMutation) CreateGiftStock(ctx context.Context, giftStock *GiftsStockInput) (*uuid.UUID, error) {
	return m.repo.CreateGiftStock(ctx, giftStock)
}

func (m *giftMutation) CreateGiftCode(ctx context.Context, giftCode *GiftsCodeInput) (*uuid.UUID, error) {
	return m.repo.CreateGiftCode(ctx, giftCode)
}

func (m *giftMutation) CreateGiftRedeemUser(ctx context.Context, giftRedeemUser *GiftsRedeemUserInput) (*uuid.UUID, error) {
	var (
		idResult *uuid.UUID
		err      error
	)
	stockGift, err := m.repo.GetStockGiftByGiftID(ctx, giftRedeemUser.GiftID)
	if err != nil {
		return nil, err
	}
	getGiftRedeemUser, _ := m.repo.GetGiftRedeemUserByGiftIDAndUserID(ctx, giftRedeemUser.GiftID, giftRedeemUser.UserID)
	if getGiftRedeemUser != nil {
		return nil, ErrUserAlreadyRedeem.WithDetails(map[string]interface{}{"gift_id": giftRedeemUser.GiftID})
	}
	if stockGift.Stock == 0 {
		return nil, ErrStockEmpty.WithDetails(map[string]interface{}{"gift_id": giftRedeemUser.GiftID})
	}
	redeemCode, err := m.repo.GetGiftCodeByGiftID(ctx, giftRedeemUser.GiftID, giftRedeemUser.GiftCode)
	if err != nil {
		return nil, ErrCodeEmpty.WithDetails(map[string]interface{}{"gift_id": giftRedeemUser.GiftID})
	}
	if redeemCode.Code == "" {
		return nil, ErrCodeEmpty.WithDetails(map[string]interface{}{"gift_id": giftRedeemUser.GiftID})
	}
	if giftRedeemUser.GiftCode == redeemCode.Code {
		idResult, err = m.repo.CreateGiftRedeemUser(ctx, giftRedeemUser)
		if err != nil {
			return nil, err
		}
		stockGift.Stock = stockGift.Stock - 1
		m.repo.UpdateStockGiftByGiftID(ctx, &stockGift.GiftID, stockGift.Stock)
		m.repo.CreateGiftsHistoryBuy(ctx, &GiftsHistoryBuyInput{
			UserID:   giftRedeemUser.UserID,
			GiftID:   giftRedeemUser.GiftID,
			TotalBuy: 1,
		})
	}
	return idResult, nil
}

func (m *giftMutation) GetRatingAggregateGiftByGiftID(ctx context.Context, giftID uuid.UUID) (GiftDetail, error) {
	gift, err := m.repo.GetGiftDetail(ctx, giftID)
	if err != nil {
		return GiftDetail{}, err
	}
	if gift.ID == uuid.Nil {
		return GiftDetail{}, ErrNotFound.WithDetails(map[string]interface{}{"gift_id": giftID})
	}
	giftRating, err := m.repo.GetRatingAggregateGiftByGiftID(ctx, giftID)
	if err != nil {
		return GiftDetail{}, err
	}
	giftDetail := GiftDetail{
		Gift:   gift,
		Rating: RoundRatingToHalf(giftRating),
	}
	return giftDetail, nil
}

func (m *giftMutation) GetRatingAllGiftsAggregate(ctx context.Context) ([]*GetRatingAllGiftsAggregate, error) {
	return m.repo.GetRatingAllGiftsAggregate(ctx)
}

func (m *giftMutation) CreateBuyTransaction(ctx context.Context, buyTransaction *GiftsStockBuy) error {
	stockGift, err := m.repo.GetStockGiftByGiftID(ctx, buyTransaction.GiftID)
	if err != nil {
		return err
	}
	if stockGift.Stock == 0 {
		return ErrStockEmpty.WithDetails(map[string]interface{}{"gift_id": buyTransaction.GiftID})
	}
	stockGift.Stock = stockGift.Stock - buyTransaction.TotalBuy
	if stockGift.Stock < 0 {
		return ErrStockEmpty.WithDetails(map[string]interface{}{"gift_id": buyTransaction.GiftID})
	}
	m.repo.UpdateStockGiftByGiftID(ctx, &stockGift.GiftID, stockGift.Stock)
	m.repo.CreateGiftsHistoryBuy(ctx, &GiftsHistoryBuyInput{
		UserID:   buyTransaction.UserID,
		GiftID:   buyTransaction.GiftID,
		TotalBuy: buyTransaction.TotalBuy,
	})
	return nil
}

func (m *giftMutation) CreateGiftRedeemUserBulk(ctx context.Context, giftRedeemUserBulk *[]GiftsRedeemUserInput, userID uuid.UUID) error {
	var (
		idGiftList         []uuid.UUID
		stockGiftMap       = make(map[uuid.UUID]GiftsStock)
		giftHistoryBuyList []GiftsHistoryBuyInput
		giftRedeemUserList []GiftsRedeemUserInput
	)
	for _, giftRedeemUser := range *giftRedeemUserBulk {
		idGiftList = append(idGiftList, giftRedeemUser.GiftID)
	}
	stockGiftList, err := m.repo.GetStockListByIDList(ctx, idGiftList)
	if err != nil {
		return err
	}
	for _, stockGift := range stockGiftList {
		stockGiftMap[stockGift.GiftID] = stockGift
	}
	for _, giftRedeemUser := range *giftRedeemUserBulk {
		giftRedeemUser.UserID = userID
		stockGift, ok := stockGiftMap[giftRedeemUser.GiftID]
		if !ok {
			return ErrStockEmpty.WithDetails(map[string]interface{}{"gift_id": giftRedeemUser.GiftID})
		}
		if stockGift.Stock == 0 {
			return ErrStockEmpty.WithDetails(map[string]interface{}{"gift_id": giftRedeemUser.GiftID})
		}
		stockGift.Stock = stockGift.Stock - 1
		if stockGift.Stock < 0 {
			return ErrStockEmpty.WithDetails(map[string]interface{}{"gift_id": giftRedeemUser.GiftID})
		}
		giftHistoryBuyList = append(giftHistoryBuyList, GiftsHistoryBuyInput{
			UserID:   giftRedeemUser.UserID,
			GiftID:   giftRedeemUser.GiftID,
			TotalBuy: 1,
		})
		giftRedeemUserList = append(giftRedeemUserList, giftRedeemUser)
		m.repo.UpdateStockGiftByGiftID(ctx, &stockGift.GiftID, stockGift.Stock)
	}
	m.repo.CreateGiftRedeemUserBulk(ctx, &giftRedeemUserList)
	m.repo.CreateGiftsHistoryBuyBulk(ctx, &giftHistoryBuyList)
	return nil
}

func (m *giftMutation) UpdateGiftPatch(ctx context.Context, gift *GiftPatchInput, id uuid.UUID) (*uuid.UUID, error) {
	return m.repo.PatchGift(ctx, gift, id)
}

func (m *giftMutation) UpdateGift(ctx context.Context, gift *GiftInput, id uuid.UUID) (*uuid.UUID, error) {
	return m.repo.UpdateGift(ctx, gift, id)
}

func (m *giftMutation) DeleteGift(ctx context.Context, id uuid.UUID) error {
	return m.repo.DeleteGift(ctx, id)
}

func RoundRatingToHalf(rating float64) float64 {
	return math.Round(rating*2) / 2
}
