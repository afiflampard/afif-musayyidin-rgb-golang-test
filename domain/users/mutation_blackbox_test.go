package users_test

import (
	"context"
	"fmt"
	"os"
	"testing"

	"github.com/afif-musyayyidin/hertz-boilerplate/config"
	"github.com/afif-musyayyidin/hertz-boilerplate/domain/users"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"golang.org/x/crypto/bcrypt"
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
func newUserMutation() users.UserMutation {
	userRepo := users.NewUserRepoImpl(testDB)
	return users.NewUserMutation(userRepo)
}

func cleanDB() {
	testDB.Exec("DELETE FROM users")
}

func TestCreateUser_Success(t *testing.T) {
	ctx := context.Background()
	mutation := newUserMutation()

	input := &users.UserInput{
		Name:     "Integration User",
		Email:    "integration@test.com",
		Password: "password123",
	}

	userID, err := mutation.CreateUser(ctx, input)

	assert.NoError(t, err)
	assert.NotNil(t, userID)

	var user users.User
	err = testDB.First(&user, "id = ?", *userID).Error
	assert.NoError(t, err)
	assert.Equal(t, input.Email, user.Email)
	assert.Equal(t, input.Name, user.Name)
}
func TestCreateUser_DuplicateEmail(t *testing.T) {
	ctx := context.Background()
	mutation := newUserMutation()

	input := &users.UserInput{
		Name:     "User One",
		Email:    "duplicate@test.com",
		Password: "password123",
	}

	_, err := mutation.CreateUser(ctx, input)
	assert.NoError(t, err)

	id, err := mutation.CreateUser(ctx, input)
	assert.Nil(t, id)
	assert.Error(t, err)
}
func TestLogin_Success(t *testing.T) {
	ctx := context.Background()
	mutation := newUserMutation()

	password := "password123"
	hashed, _ := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)

	user := users.User{
		ID:       uuid.New(),
		Name:     "Login User",
		Email:    "login@test.com",
		Password: string(hashed),
	}

	err := testDB.Create(&user).Error
	assert.NoError(t, err)

	loginInput := &users.Login{
		Email:    user.Email,
		Password: password,
	}

	token, err := mutation.Login(ctx, loginInput)

	assert.NoError(t, err)
	assert.NotNil(t, token)
	assert.NotEmpty(t, *token)
}

func TestLogin_WrongPassword(t *testing.T) {
	ctx := context.Background()
	mutation := newUserMutation()

	password := "password123"
	hashed, _ := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)

	user := users.User{
		ID:       uuid.New(),
		Name:     "Wrong Password User",
		Email:    "wrongpass@test.com",
		Password: string(hashed),
	}

	err := testDB.Create(&user).Error
	assert.NoError(t, err)

	loginInput := &users.Login{
		Email:    user.Email,
		Password: "wrong-password",
	}

	token, err := mutation.Login(ctx, loginInput)

	assert.Nil(t, token)
	assert.Error(t, err)
}
func TestLogin_UserNotFound(t *testing.T) {
	ctx := context.Background()
	mutation := newUserMutation()

	loginInput := &users.Login{
		Email:    "notfound@test.com",
		Password: "password",
	}

	token, err := mutation.Login(ctx, loginInput)

	assert.Nil(t, token)
	assert.Error(t, err)
}
func TestGetUserByEmail_Success(t *testing.T) {
	ctx := context.Background()
	mutation := newUserMutation()

	user := users.User{
		ID:       uuid.New(),
		Name:     "Get Email User",
		Email:    "get@email.com",
		Password: "hashed",
	}

	testDB.Create(&user)

	result, err := mutation.GetUserByEmail(ctx, user.Email)

	assert.NoError(t, err)
	assert.NotNil(t, result)
	assert.Equal(t, user.Email, result.Email)
}
func TestGetUserByID_Success(t *testing.T) {
	ctx := context.Background()
	mutation := newUserMutation()

	user := users.User{
		ID:       uuid.New(),
		Name:     "Get ID User",
		Email:    "getid@test.com",
		Password: "hashed",
	}

	testDB.Create(&user)

	result, err := mutation.GetUserByID(ctx, user.ID)

	assert.NoError(t, err)
	assert.NotNil(t, result)
	assert.Equal(t, user.ID, result.ID)
}

func TestGetUserList_Success(t *testing.T) {
	ctx := context.Background()
	mutation := newUserMutation()

	testDB.Create(&users.User{
		ID:       uuid.New(),
		Name:     "User 1",
		Email:    "user1@test.com",
		Password: "hashed",
	})

	testDB.Create(&users.User{
		ID:       uuid.New(),
		Name:     "User 2",
		Email:    "user2@test.com",
		Password: "hashed",
	})

	usersList, err := mutation.GetUserList(ctx)

	assert.NoError(t, err)
	assert.True(t, len(usersList) >= 2)
}

func TestUpdateUser_Success(t *testing.T) {
	ctx := context.Background()
	mutation := newUserMutation()

	user := users.User{
		ID:       uuid.New(),
		Name:     "Old Name",
		Email:    "update@test.com",
		Password: "hashed",
	}

	testDB.Create(&user)

	updateInput := &users.UserInput{
		Name:     "New Name",
		Email:    "update@test.com",
		Password: "new-password",
	}

	id, err := mutation.UpdateUser(ctx, updateInput, user.ID)

	assert.NoError(t, err)
	assert.NotNil(t, id)

	var updated users.User
	err = testDB.First(&updated, "id = ?", user.ID).Error
	assert.NoError(t, err)
	assert.Equal(t, "New Name", updated.Name)
}
