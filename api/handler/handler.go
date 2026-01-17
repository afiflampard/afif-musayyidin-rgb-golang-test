package handler

import (
	"context"
	"strconv"

	"github.com/afif-musyayyidin/hertz-boilerplate/api/service"
	"github.com/afif-musyayyidin/hertz-boilerplate/domain/gifts"
	"github.com/afif-musyayyidin/hertz-boilerplate/domain/infra"
	"github.com/afif-musyayyidin/hertz-boilerplate/domain/users"
	"github.com/cloudwego/hertz/pkg/app"
	"github.com/google/uuid"
)

type AppHandler struct {
	svc *service.Service
}

func NewAppHandler(svc *service.Service) *AppHandler {
	return &AppHandler{svc: svc}
}

func (h *AppHandler) CreateUser(ctx context.Context, c *app.RequestContext) {
	var user users.UserInput
	if err := c.Bind(&user); err != nil {
		infra.JSONError(c, 400, "Bad Request", err)
		return
	}

	id, err := h.svc.CreateUser(ctx, &user)
	if err != nil {
		infra.JSONError(c, 500, "Internal Server Error", err)
		return
	}

	infra.JSONSuccess(c, id, "User created successfully")
}

func (h *AppHandler) LoginUser(ctx context.Context, c *app.RequestContext) {
	var loginRequest users.Login
	if err := c.Bind(&loginRequest); err != nil {
		infra.JSONError(c, 400, "Bad Request", err)
		return
	}

	if loginRequest.Email == "" || loginRequest.Password == "" {
		infra.JSONError(c, 400, "missing email or password", nil)
		return
	}

	token, err := h.svc.LoginUser(ctx, loginRequest)
	if err != nil {
		infra.JSONError(c, 500, "Internal Server Error", err)
		return
	}
	infra.JSONSuccess(c, token, "Login successful")
}

func (h *AppHandler) GetUserByID(ctx context.Context, c *app.RequestContext) {
	idUser := c.GetString("id")
	if idUser == "" {
		infra.JSONError(c, 400, "missing user ID", nil)
		return
	}

	user, err := h.svc.GetUserByID(ctx, uuid.MustParse(idUser))
	if err != nil {
		infra.JSONError(c, 500, "Internal Server Error", err)
		return
	}

	infra.JSONSuccess(c, user, "User found")
}

func (h *AppHandler) GetUserList(ctx context.Context, c *app.RequestContext) {
	userList, err := h.svc.GetUserList(ctx)
	if err != nil {
		infra.JSONError(c, 400, "User not found", nil)
		return
	}
	infra.JSONSuccess(c, userList, "User list")
}

func (h *AppHandler) UpdateUser(ctx context.Context, c *app.RequestContext) {
	var user users.UserInput
	if err := c.Bind(&user); err != nil {
		infra.JSONError(c, 400, "Bad Request", err)
		return
	}

	idUser := c.Param("id")
	if idUser == "" {
		infra.JSONError(c, 400, "missing user ID", nil)
		return
	}
	userID := uuid.MustParse(idUser)
	id, err := h.svc.UpdateUser(ctx, user, userID)
	if err != nil {
		infra.JSONError(c, 500, "Internal Server Error", err)
		return
	}
	infra.JSONSuccess(c, id, "User updated successfully")
}

func (h *AppHandler) CreateGift(ctx context.Context, c *app.RequestContext) {
	var gift gifts.GiftInput
	if err := c.Bind(&gift); err != nil {
		infra.JSONError(c, 400, "Bad Request", err)
		return
	}

	id, err := h.svc.CreateGift(ctx, &gift)
	if err != nil {
		infra.JSONError(c, 500, "Internal Server Error", err)
		return
	}
	infra.JSONSuccess(c, id, "Gift created successfully")
}

func (h *AppHandler) GetGiftList(ctx context.Context, c *app.RequestContext) {
	var (
		limit int
		page  int
		err   error
	)
	getLimit := c.Query("limit")
	if getLimit == "" {
		limit = 0
	} else {
		limit, err = strconv.Atoi(getLimit)
		if err != nil {
			infra.JSONError(c, 400, "Bad Request", err)
			return
		}
	}
	getPage := c.Query("page")
	if getPage == "" {
		page = 1
	} else {
		page, err = strconv.Atoi(getPage)
		if err != nil {
			infra.JSONError(c, 400, "Bad Request", err)
			return
		}
	}
	search := c.Query("search")
	sortBy := c.Query("sortBy")
	sorting := c.Query("sorting")

	giftList, err := h.svc.GetGiftList(ctx, limit, page, search, sortBy, sorting)
	if err != nil {
		infra.JSONError(c, 400, "Gift not found", nil)
		return
	}
	infra.JSONSuccess(c, giftList, "Gift list")
}

func (h *AppHandler) GetGiftByID(ctx context.Context, c *app.RequestContext) {
	idGift := c.Param("id")
	if idGift == "" {
		infra.JSONError(c, 400, "missing gift ID", nil)
		return
	}
	gift, err := h.svc.GetGiftByID(ctx, uuid.MustParse(idGift))
	if err != nil {
		infra.JSONError(c, 500, "Internal Server Error", err)
		return
	}
	infra.JSONSuccess(c, gift, "Gift found")
}

func (h *AppHandler) CreateGiftStock(ctx context.Context, c *app.RequestContext) {
	var giftStock gifts.GiftsStockInput
	if err := c.Bind(&giftStock); err != nil {
		infra.JSONError(c, 400, "Bad Request", err)
		return
	}
	id, err := h.svc.CreateGiftStock(ctx, &giftStock)
	if err != nil {
		infra.JSONError(c, 500, "Internal Server Error", err)
		return
	}
	infra.JSONSuccess(c, id, "Gift stock created successfully")
}

func (h *AppHandler) UpdateGiftPatch(ctx context.Context, c *app.RequestContext) {
	var giftPatch gifts.GiftPatchInput
	idGift := c.Param("id")
	if idGift == "" {
		infra.JSONError(c, 400, "missing gift ID", nil)
		return
	}
	if err := c.Bind(&giftPatch); err != nil {
		infra.JSONError(c, 400, "Bad Request", err)
		return
	}
	id, err := h.svc.UpdateGiftPatch(ctx, &giftPatch, uuid.MustParse(idGift))
	if err != nil {
		infra.JSONError(c, 500, "Internal Server Error", err)
		return
	}
	infra.JSONSuccess(c, id, "Gift updated successfully")
}

func (h *AppHandler) UpdateGift(ctx context.Context, c *app.RequestContext) {
	var gift gifts.GiftInput
	idGift := c.Param("id")
	if idGift == "" {
		infra.JSONError(c, 400, "missing gift ID", nil)
		return
	}
	if err := c.Bind(&gift); err != nil {
		infra.JSONError(c, 400, "Bad Request", err)
		return
	}
	id, err := h.svc.UpdateGift(ctx, &gift, uuid.MustParse(idGift))
	if err != nil {
		infra.JSONError(c, 500, "Internal Server Error", err)
		return
	}
	infra.JSONSuccess(c, id, "Gift updated successfully")
}

func (h *AppHandler) CreateGiftCode(ctx context.Context, c *app.RequestContext) {
	var giftCode gifts.GiftsCodeInput
	if err := c.Bind(&giftCode); err != nil {
		infra.JSONError(c, 400, "Bad Request", err)
		return
	}
	id, err := h.svc.CreateGiftCode(ctx, &giftCode)
	if err != nil {
		infra.JSONError(c, 500, "Internal Server Error", err)
		return
	}
	infra.JSONSuccess(c, id, "Gift code created successfully")
}

func (h *AppHandler) CreateGiftRedeemUser(ctx context.Context, c *app.RequestContext) {
	var giftRedeemUser gifts.GiftsRedeemUserInput
	giftID := c.Param("id")
	if giftID == "" {
		infra.JSONError(c, 400, "missing gift ID", nil)
		return
	}
	userID := c.GetString("id")
	if userID == "" {
		infra.JSONError(c, 400, "missing user ID", nil)
		return
	}
	if err := c.Bind(&giftRedeemUser); err != nil {
		infra.JSONError(c, 400, "Bad Request", err)
		return
	}
	giftRedeemUser.GiftID = uuid.MustParse(giftID)
	giftRedeemUser.UserID = uuid.MustParse(userID)
	id, err := h.svc.CreateGiftRedeemUser(ctx, &giftRedeemUser)
	if err != nil {
		infra.JSONError(c, 500, "Internal Server Error", err)
		return
	}
	infra.JSONSuccess(c, id, "Gift redeem user created successfully")
}

func (h *AppHandler) CreateGiftRating(ctx context.Context, c *app.RequestContext) {
	var giftRating gifts.GiftsRatingInput
	giftID := c.Param("id")
	if giftID == "" {
		infra.JSONError(c, 400, "missing gift ID", nil)
		return
	}
	userID := c.GetString("id")
	if userID == "" {
		infra.JSONError(c, 400, "missing user ID", nil)
		return
	}
	if err := c.Bind(&giftRating); err != nil {
		infra.JSONError(c, 400, "Bad Request", err)
		return
	}
	giftRating.GiftID = uuid.MustParse(giftID)
	giftRating.UserID = uuid.MustParse(userID)
	id, err := h.svc.CreateGiftRating(ctx, &giftRating)
	if err != nil {
		infra.JSONError(c, 500, "Internal Server Error", err)
		return
	}
	infra.JSONSuccess(c, id, "Gift rating created successfully")
}

func (h *AppHandler) DeleteGift(ctx context.Context, c *app.RequestContext) {
	idGift := c.Param("id")
	if idGift == "" {
		infra.JSONError(c, 400, "missing gift ID", nil)
		return
	}
	err := h.svc.DeleteGift(ctx, uuid.MustParse(idGift))
	if err != nil {
		infra.JSONError(c, 500, "Internal Server Error", err)
		return
	}
	infra.JSONSuccess(c, nil, "Gift deleted successfully")
}

func (h *AppHandler) CreateGiftRedeemUserBulk(ctx context.Context, c *app.RequestContext) {
	var giftRedeemUserBulk []gifts.GiftsRedeemUserInput
	if err := c.Bind(&giftRedeemUserBulk); err != nil {
		infra.JSONError(c, 400, "Bad Request", err)
		return
	}
	userID := c.GetString("id")
	if userID == "" {
		infra.JSONError(c, 400, "missing user ID", nil)
		return
	}

	err := h.svc.CreateGiftRedeemUserBulk(ctx, &giftRedeemUserBulk, uuid.MustParse(userID))
	if err != nil {
		infra.JSONError(c, 500, "Internal Server Error", err)
		return
	}
	infra.JSONSuccess(c, nil, "Gift redeem user bulk created successfully")
}
