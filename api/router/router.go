package router

import (
	"context"

	"github.com/afif-musyayyidin/hertz-boilerplate/api/handler"
	"github.com/afif-musyayyidin/hertz-boilerplate/api/service"
	"github.com/afif-musyayyidin/hertz-boilerplate/domain/gifts"
	"github.com/afif-musyayyidin/hertz-boilerplate/domain/users"
	"github.com/afif-musyayyidin/hertz-boilerplate/middleware"
	"github.com/cloudwego/hertz/pkg/app/server"
	"github.com/jmoiron/sqlx"
	"gorm.io/gorm"
)

func SetupRouter(ctx context.Context, h *server.Hertz, db *sqlx.DB, dbGorm *gorm.DB) {
	repoUsers := users.NewUserRepoImpl(dbGorm)
	repoGifts := gifts.NewRepository(dbGorm)

	authMiddleware := middleware.AuthMiddleware()
	svc := service.NewService(ctx, db, repoUsers, repoGifts)
	handler := handler.NewAppHandler(svc)

	users := h.Group("/users")
	{
		users.POST("/create", handler.CreateUser)
		users.POST("/login", handler.LoginUser)
		users.GET("/get/me", authMiddleware, handler.GetUserByID)
		users.GET("/get-all", authMiddleware, handler.GetUserList)
		users.PUT("/update/:id", authMiddleware, handler.UpdateUser)
	}
	gifts := h.Group("/gifts")
	{
		gifts.POST("/create/code", authMiddleware, handler.CreateGiftCode)
		gifts.POST("/", authMiddleware, handler.CreateGift)
		gifts.GET("/:id", authMiddleware, handler.GetGiftByID)
		gifts.GET("/", authMiddleware, handler.GetGiftList)
		gifts.POST("/create/stock", authMiddleware, handler.CreateGiftStock)
		gifts.PATCH("/:id", authMiddleware, handler.UpdateGiftPatch)
		gifts.PUT("/:id", authMiddleware, handler.UpdateGift)
		gifts.POST("/:id/redeem", authMiddleware, handler.CreateGiftRedeemUser)
		gifts.POST("/:id/rating", authMiddleware, handler.CreateGiftRating)
		gifts.DELETE("/:id", authMiddleware, handler.DeleteGift)
		gifts.POST("/redeem", authMiddleware, handler.CreateGiftRedeemUserBulk)
	}
}
