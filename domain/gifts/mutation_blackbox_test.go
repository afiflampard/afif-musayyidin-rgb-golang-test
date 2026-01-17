package gifts_test

import (
	"context"
	"fmt"
	"os"
	"testing"
	"time"

	"github.com/afif-musyayyidin/hertz-boilerplate/config"
	"github.com/afif-musyayyidin/hertz-boilerplate/domain/gifts"
	"github.com/afif-musyayyidin/hertz-boilerplate/domain/users"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

var (
	testDB *gorm.DB
	err    error
)

func TestMain(m *testing.M) {
	cfg := config.LoadConfig()

	dsn := fmt.Sprintf(
		"host=%s port=%d user=%s password=%s dbname=%s sslmode=disable",
		cfg.DBHost,
		cfg.DBPort,
		cfg.DBUser,
		cfg.DBPassword,
		cfg.DBName,
	)

	testDB, err = gorm.Open(postgres.Open(dsn), &gorm.Config{})

	if err != nil {
		panic("failed to connect database")
	}

	cleanDB()
	code := m.Run()
	os.Exit(code)
}

func cleanDB() {
	testDB.Exec("DELETE FROM gifts_history_buy")
	testDB.Exec("DELETE FROM gifts_redeem_user")
	testDB.Exec("DELETE FROM gifts_code")
	testDB.Exec("DELETE FROM gifts_stock")
	testDB.Exec("DELETE FROM gifts_rating")
	testDB.Exec("DELETE FROM gifts")
	testDB.Exec("DELETE FROM users")
}

func newMutation() gifts.GiftMutation {
	giftRepo := gifts.NewRepository(testDB)
	return gifts.NewGiftMutation(giftRepo)
}

func TestCreateGift_Success(t *testing.T) {
	ctx := context.Background()

	mutation := newMutation()

	input := &gifts.GiftInput{
		Name:     "Gift Test",
		ImageURL: "https://example.com/gift.png",
		Price:    10000,
	}

	id, err := mutation.CreateGift(ctx, input)

	assert.NoError(t, err)
	assert.NotNil(t, id)

	var gift gifts.Gift
	err = testDB.First(&gift, "id = ?", *id).Error
	assert.NoError(t, err)
	assert.Equal(t, input.Name, gift.Name)
}

func TestCreateGiftRating_Success(t *testing.T) {
	ctx := context.Background()

	mutation := newMutation()

	giftInput := &gifts.GiftInput{
		Name:     "Gift Rating Test",
		ImageURL: "https://example.com/gift-rating.png",
		Price:    20000,
	}

	giftID, err := mutation.CreateGift(ctx, giftInput)
	assert.NoError(t, err)
	assert.NotNil(t, giftID)

	userID := uuid.MustParse("bab3aa3f-a474-4fcf-b0e6-9e90e835839c")
	user := users.User{
		ID:       userID,
		Name:     "Test User",
		Email:    "test@user.com",
		Password: "hashed-password",
	}

	err = testDB.Create(&user).Error
	assert.NoError(t, err)

	ratingInput := &gifts.GiftsRatingInput{
		GiftID: *giftID,
		UserID: userID,
		Rating: 4.5,
	}

	ratingID, err := mutation.CreateGiftRating(ctx, ratingInput)

	assert.NoError(t, err)
	assert.NotNil(t, ratingID)

	var giftRating gifts.GiftsRating
	err = testDB.First(&giftRating, "id = ?", *ratingID).Error
	assert.NoError(t, err)
	assert.Equal(t, ratingInput.Rating, giftRating.Rating)

	var gift gifts.Gift
	err = testDB.First(&gift, "id = ?", *giftID).Error
	assert.NoError(t, err)
	assert.Equal(t, 4.5, gift.Rating)
}

func TestCreateGiftStock_Success(t *testing.T) {
	ctx := context.Background()

	mutation := newMutation()

	giftInput := &gifts.GiftInput{
		Name:     "Gift Stock Test",
		ImageURL: "https://example.com/gift-stock.png",
		Price:    15000,
	}

	giftID, err := mutation.CreateGift(ctx, giftInput)
	assert.NoError(t, err)
	assert.NotNil(t, giftID)

	stockInput := &gifts.GiftsStockInput{
		GiftID: *giftID,
		Stock:  50,
	}

	stockID, err := mutation.CreateGiftStock(ctx, stockInput)

	assert.NoError(t, err)
	assert.NotNil(t, stockID)

	var giftStock gifts.GiftsStock
	err = testDB.First(&giftStock, "id = ?", *stockID).Error
	assert.NoError(t, err)
	assert.Equal(t, stockInput.Stock, giftStock.Stock)
	assert.Equal(t, *giftID, giftStock.GiftID)
}

func TestCreateGiftCode_Success(t *testing.T) {
	ctx := context.Background()

	mutation := newMutation()

	giftInput := &gifts.GiftInput{
		Name:     "Gift Code Test",
		ImageURL: "https://example.com/gift-code.png",
		Price:    25000,
	}

	giftID, err := mutation.CreateGift(ctx, giftInput)
	assert.NoError(t, err)
	assert.NotNil(t, giftID)

	expiredAt := time.Now().Add(24 * time.Hour)

	codeInput := &gifts.GiftsCodeInput{
		GiftID:    *giftID,
		Code:      "GIFT-CODE-TEST-001",
		ExpiredAt: expiredAt,
	}

	codeID, err := mutation.CreateGiftCode(ctx, codeInput)

	assert.NoError(t, err)
	assert.NotNil(t, codeID)

	var giftCode gifts.GiftsCode
	err = testDB.First(&giftCode, "id = ?", *codeID).Error
	assert.NoError(t, err)

	assert.Equal(t, codeInput.Code, giftCode.Code)
	assert.Equal(t, *giftID, giftCode.GiftID)
}

func TestCreateGiftRedeemUser_Success(t *testing.T) {
	ctx := context.Background()
	mutation := newMutation()

	t.Cleanup(func() {
		cleanDB()
	})

	userID := uuid.New()

	user := users.User{
		ID:       userID,
		Name:     "Test User",
		Email:    "test@user.com",
		Password: "hashed-password",
	}

	err := testDB.Create(&user).Error
	assert.NoError(t, err)

	giftInput := &gifts.GiftInput{
		Name:     "Gift Redeem Test",
		ImageURL: "https://example.com/gift-redeem.png",
		Price:    30000,
	}

	giftID, err := mutation.CreateGift(ctx, giftInput)
	assert.NoError(t, err)
	assert.NotNil(t, giftID)

	stockInput := &gifts.GiftsStockInput{
		GiftID: *giftID,
		Stock:  1,
	}

	_, err = mutation.CreateGiftStock(ctx, stockInput)
	assert.NoError(t, err)

	code := "REDEEM-CODE-001"
	expiredAt := time.Now().Add(24 * time.Hour)

	codeInput := &gifts.GiftsCodeInput{
		GiftID:    *giftID,
		Code:      code,
		ExpiredAt: expiredAt,
	}

	_, err = mutation.CreateGiftCode(ctx, codeInput)
	assert.NoError(t, err)

	redeemInput := &gifts.GiftsRedeemUserInput{
		GiftID:   *giftID,
		UserID:   userID,
		GiftCode: code,
	}

	redeemID, err := mutation.CreateGiftRedeemUser(ctx, redeemInput)

	assert.NoError(t, err)
	assert.NotNil(t, redeemID)

	var redeem gifts.GiftsRedeemUser
	err = testDB.First(&redeem, "id = ?", *redeemID).Error
	assert.NoError(t, err)
	assert.Equal(t, userID, redeem.UserID)
	assert.Equal(t, *giftID, redeem.GiftID)

	var stock gifts.GiftsStock
	err = testDB.First(&stock, "gift_id = ?", *giftID).Error
	assert.NoError(t, err)
	assert.Equal(t, 0, stock.Stock)
	var history gifts.GiftsHistoryBuy
	err = testDB.First(
		&history,
		"gift_id = ? AND user_id = ?",
		*giftID,
		userID,
	).Error

	assert.NoError(t, err)
	assert.Equal(t, 1, history.TotalBuy)
}
