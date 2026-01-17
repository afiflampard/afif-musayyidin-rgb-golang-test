package users

import (
	"context"

	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

type UserRepo interface {
	CreateUser(ctx context.Context, user *UserInput) (*uuid.UUID, error)
	GetUserByEmail(ctx context.Context, email string) (*User, error)
	GetUserByID(ctx context.Context, id uuid.UUID) (*User, error)
	GetUserList(ctx context.Context) ([]User, error)
	UpdateUser(ctx context.Context, user *UserInput, id uuid.UUID) (*uuid.UUID, error)
}

type UserRepoImpl struct {
	db *gorm.DB
}

func NewUserRepoImpl(db *gorm.DB) UserRepo {
	return &UserRepoImpl{db: db}
}

func (r *UserRepoImpl) CreateUser(ctx context.Context, user *UserInput) (*uuid.UUID, error) {
	newUser := NewUser(*user)
	password, err := bcrypt.GenerateFromPassword([]byte(user.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}
	newUser.Password = string(password)
	if err := r.db.WithContext(ctx).Create(newUser).Error; err != nil {
		return nil, err
	}
	return &newUser.ID, nil
}

func (r *UserRepoImpl) GetUserByEmail(ctx context.Context, email string) (*User, error) {
	var user User
	if err := r.db.WithContext(ctx).Where("email = ?", email).First(&user).Error; err != nil {
		return nil, err
	}
	return &user, nil
}

func (r *UserRepoImpl) GetUserByID(ctx context.Context, id uuid.UUID) (*User, error) {
	var user User
	if err := r.db.WithContext(ctx).Where("id = ?", id).First(&user).Error; err != nil {
		return nil, err
	}
	return &user, nil
}

func (r *UserRepoImpl) GetUserList(ctx context.Context) ([]User, error) {
	var users []User
	if err := r.db.WithContext(ctx).Find(&users).Error; err != nil {
		return nil, err
	}
	return users, nil
}

func (r *UserRepoImpl) UpdateUser(ctx context.Context, user *UserInput, id uuid.UUID) (*uuid.UUID, error) {
	newUser := NewUser(*user)
	newUser.ID = id
	if err := r.db.WithContext(ctx).Save(newUser).Error; err != nil {
		return nil, err
	}
	return &newUser.ID, nil
}
