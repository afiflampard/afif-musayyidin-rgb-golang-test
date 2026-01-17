package gifts

import "github.com/afif-musyayyidin/hertz-boilerplate/domain/infra"

var (
	ErrNotFound          = infra.New("NOT_FOUND", "Not found")
	ErrInvalidInput      = infra.New("INVALID_INPUT", "Invalid input")
	ErrInternal          = infra.New("INTERNAL_SERVER_ERROR", "Internal server error")
	ErrStockEmpty        = infra.New("STOCK_EMPTY", "Stock is empty")
	ErrCodeEmpty         = infra.New("CODE_EMPTY", "Code is empty")
	ErrCodeUsed          = infra.New("CODE_USED", "Code is used")
	ErrUserAlreadyRedeem = infra.New("USER_ALREADY_REDEEM", "User already redeem")
)
