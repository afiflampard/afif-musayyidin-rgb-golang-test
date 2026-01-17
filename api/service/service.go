package service

import (
	"context"

	gifts "github.com/afif-musyayyidin/hertz-boilerplate/domain/gifts"
	users "github.com/afif-musyayyidin/hertz-boilerplate/domain/users"
	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"
)

type Service struct {
	repoUsers users.UserRepo
	repoGifts gifts.Repository
	db        *sqlx.DB
}

func NewService(ctx context.Context, db *sqlx.DB, repoUsers users.UserRepo, repoGifts gifts.Repository) *Service {
	return &Service{
		db:        db,
		repoUsers: repoUsers,
		repoGifts: repoGifts,
	}
}

func (s *Service) CreateUser(ctx context.Context, u *users.UserInput) (*uuid.UUID, error) {
	mutation := users.NewUserMutation(s.repoUsers)
	idResult, err := mutation.CreateUser(ctx, u)
	if err != nil {
		return nil, err
	}
	return idResult, nil
}

func (s *Service) LoginUser(ctx context.Context, user users.Login) (*string, error) {
	mutation := users.NewUserMutation(s.repoUsers)
	token, err := mutation.Login(ctx, &user)
	if err != nil {
		return nil, err
	}
	return token, nil
}

func (s *Service) GetUserByID(ctx context.Context, id uuid.UUID) (*users.User, error) {
	mutation := users.NewUserMutation(s.repoUsers)
	user, err := mutation.GetUserByID(ctx, id)
	if err != nil {
		return nil, err
	}
	return user, nil
}

func (s *Service) GetUserByEmail(ctx context.Context, email string) (*users.User, error) {
	mutation := users.NewUserMutation(s.repoUsers)
	user, err := mutation.GetUserByEmail(ctx, email)
	if err != nil {
		return nil, err
	}
	return user, nil
}

func (s *Service) GetUserList(ctx context.Context) ([]users.User, error) {
	mutation := users.NewUserMutation(s.repoUsers)
	userList, err := mutation.GetUserList(ctx)
	if err != nil {
		return nil, err
	}
	return userList, nil
}

func (s *Service) UpdateUser(ctx context.Context, user users.UserInput, id uuid.UUID) (*uuid.UUID, error) {
	mutation := users.NewUserMutation(s.repoUsers)
	idResult, err := mutation.UpdateUser(ctx, &user, id)
	if err != nil {
		return nil, err
	}
	return idResult, nil
}

func (s *Service) CreateGift(ctx context.Context, u *gifts.GiftInput) (*uuid.UUID, error) {
	mutation := gifts.NewGiftMutation(s.repoGifts)
	idResult, err := mutation.CreateGift(ctx, u)
	if err != nil {
		return nil, err
	}
	return idResult, nil
}

func (s *Service) GetGiftList(ctx context.Context, limit int, page int, search string, sortBy, sorting string) ([]gifts.Gift, error) {
	mutation := gifts.NewGiftMutation(s.repoGifts)
	giftList, err := mutation.GetGiftsList(ctx, limit, page, search, sortBy, sorting)
	if err != nil {
		return nil, err
	}
	return giftList, nil
}

func (s *Service) GetGiftByID(ctx context.Context, id uuid.UUID) (*gifts.Gift, error) {
	mutation := gifts.NewGiftMutation(s.repoGifts)
	gift, err := mutation.GetGiftDetail(ctx, id)
	if err != nil {
		return nil, err
	}
	return &gift, nil
}
func (s *Service) CreateGiftStock(ctx context.Context, u *gifts.GiftsStockInput) (*uuid.UUID, error) {
	mutation := gifts.NewGiftMutation(s.repoGifts)
	idResult, err := mutation.CreateGiftStock(ctx, u)
	if err != nil {
		return nil, err
	}
	return idResult, nil
}

func (s *Service) UpdateGiftPatch(ctx context.Context, gift *gifts.GiftPatchInput, id uuid.UUID) (*uuid.UUID, error) {
	mutation := gifts.NewGiftMutation(s.repoGifts)
	idResult, err := mutation.UpdateGiftPatch(ctx, gift, id)
	if err != nil {
		return nil, err
	}
	return idResult, nil
}

func (s *Service) UpdateGift(ctx context.Context, gift *gifts.GiftInput, id uuid.UUID) (*uuid.UUID, error) {
	mutation := gifts.NewGiftMutation(s.repoGifts)
	idResult, err := mutation.UpdateGift(ctx, gift, id)
	if err != nil {
		return nil, err
	}
	return idResult, nil
}

func (s *Service) CreateGiftCode(ctx context.Context, giftCode *gifts.GiftsCodeInput) (*uuid.UUID, error) {
	mutation := gifts.NewGiftMutation(s.repoGifts)
	idResult, err := mutation.CreateGiftCode(ctx, giftCode)
	if err != nil {
		return nil, err
	}
	return idResult, nil
}

func (s *Service) CreateGiftRedeemUser(ctx context.Context, giftRedeemUser *gifts.GiftsRedeemUserInput) (*uuid.UUID, error) {
	mutation := gifts.NewGiftMutation(s.repoGifts)
	idResult, err := mutation.CreateGiftRedeemUser(ctx, giftRedeemUser)
	if err != nil {
		return nil, err
	}
	return idResult, nil
}

func (s *Service) CreateGiftRating(ctx context.Context, giftRating *gifts.GiftsRatingInput) (*uuid.UUID, error) {
	mutation := gifts.NewGiftMutation(s.repoGifts)
	idRating, err := mutation.CreateGiftRating(ctx, giftRating)
	if err != nil {
		return nil, err
	}
	return idRating, nil
}

func (s *Service) DeleteGift(ctx context.Context, id uuid.UUID) error {
	mutation := gifts.NewGiftMutation(s.repoGifts)
	err := mutation.DeleteGift(ctx, id)
	if err != nil {
		return err
	}
	return nil
}

func (s *Service) CreateGiftRedeemUserBulk(ctx context.Context, giftRedeemUserBulk *[]gifts.GiftsRedeemUserInput, userID uuid.UUID) error {
	mutation := gifts.NewGiftMutation(s.repoGifts)
	err := mutation.CreateGiftRedeemUserBulk(ctx, giftRedeemUserBulk, userID)
	if err != nil {
		return err
	}
	return nil
}
