package main

import (
	"context"
	"log/slog"

	apporder "github.com/nguyenvancobd/trading-backend/internal/app/order"
	"github.com/nguyenvancobd/trading-backend/internal/config"
	"github.com/nguyenvancobd/trading-backend/internal/infra/mysql"
	"github.com/nguyenvancobd/trading-backend/internal/logger"
	httptransport "github.com/nguyenvancobd/trading-backend/internal/transport/http"
)

func main() {
	// Load config
	cfg := config.Load()

	// Khởi tạo logger
	log := logger.New(cfg)
	log.Info("starting api service", slog.String("port", cfg.HTTP.Port))

	// Kết nối MySQL
	db, err := mysql.NewDB(context.Background(), cfg.DB.DSN)
	if err != nil {
		log.Error("failed to connect mysql", slog.Any("err", err))
		return
	}
	defer db.Close()
	log.Info("connected to mysql")

	// Khởi tạo repository + service
	orderRepo := mysql.NewOrderRepository(db)
	orderSvc := apporder.NewService(orderRepo)

	// Khởi tạo HTTP router
	r := httptransport.NewRouter(orderSvc)

	if err := r.Run(cfg.HTTP.Port); err != nil {
		log.Error("server stopped with error", slog.Any("err", err))
	}
}