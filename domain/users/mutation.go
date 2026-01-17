package users

import (
	"context"
	"time"

	"github.com/afif-musyayyidin/hertz-boilerplate/middleware"
	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
)

type UserMutation interface {
	CreateUser(ctx context.Context, user *UserInput) (*uuid.UUID, error)
	Login(ctx context.Context, user *Login) (*string, error)
	GetUserByEmail(ctx context.Context, email string) (*User, error)
	GetUserByID(ctx context.Context, id uuid.UUID) (*User, error)
	GetUserList(ctx context.Context) ([]User, error)
	UpdateUser(ctx context.Context, user *UserInput, id uuid.UUID) (*uuid.UUID, error)
}

type userMutation struct {
	repo UserRepo
}

func NewUserMutation(repo UserRepo) UserMutation {
	return &userMutation{repo: repo}
}

func (m *userMutation) CreateUser(ctx context.Context, user *UserInput) (*uuid.UUID, error) {
	userFetch, _ := m.repo.GetUserByEmail(ctx, user.Email)
	if userFetch != nil {
		return nil, ErrInvalidInput.WithDetails(map[string]interface{}{"email": user.Email})
	}
	id, err := m.repo.CreateUser(ctx, user)
	if err != nil {
		return nil, ErrInternal.WithDetails(map[string]interface{}{"error": err})
	}
	return id, nil
}

func (m *userMutation) Login(ctx context.Context, user *Login) (*string, error) {
	userFetch, err := m.repo.GetUserByEmail(ctx, user.Email)
	if err != nil {
		return nil, ErrInternal.WithDetails(map[string]interface{}{"error": err})
	}
	if userFetch == nil {
		return nil, ErrNotFound.WithDetails(map[string]interface{}{"email": user.Email})
	}

	if err := bcrypt.CompareHashAndPassword([]byte(userFetch.Password), []byte(user.Password)); err != nil {
		return nil, ErrInvalidInput.WithDetails(map[string]interface{}{"password": user.Password})
	}
	token, err := middleware.GenerateToken(userFetch.ID, userFetch.Name, userFetch.Email, 24*time.Hour)
	if err != nil {
		return nil, ErrInternal.WithDetails(map[string]interface{}{"error": err})
	}
	return &token, nil
}

func (m *userMutation) GetUserByEmail(ctx context.Context, email string) (*User, error) {
	return m.repo.GetUserByEmail(ctx, email)
}

func (m *userMutation) GetUserByID(ctx context.Context, id uuid.UUID) (*User, error) {
	return m.repo.GetUserByID(ctx, id)
}

func (m *userMutation) GetUserList(ctx context.Context) ([]User, error) {
	return m.repo.GetUserList(ctx)
}

func (m *userMutation) UpdateUser(ctx context.Context, user *UserInput, id uuid.UUID) (*uuid.UUID, error) {
	return m.repo.UpdateUser(ctx, user, id)
}
