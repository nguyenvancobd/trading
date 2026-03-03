package http

import (
	"net/http"

	"github.com/gin-gonic/gin"
	apporder "github.com/nguyenvancobd/trading-backend/internal/app/order"
)

// NewRouter khởi tạo Gin router và đăng ký các route HTTP.
func NewRouter(orderSvc *apporder.Service) *gin.Engine {
	r := gin.Default()

	// Route demo để kiểm tra server
	r.GET("/ping", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"message": "pong"})
	})

	// TODO: sau này thêm các route /api/v1/orders sử dụng orderSvc
	_ = orderSvc

	return r
}

