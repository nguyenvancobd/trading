package mysql

import (
	"context"
	"time"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// DB wrap gorm.DB để dùng khắp ứng dụng.
type DB struct {
	Conn *gorm.DB // Đổi tên thành Conn để tránh nhầm lẫn với type DB
}

// NewDB tạo kết nối MySQL sử dụng GORM.
func NewDB(ctx context.Context, dsn string) (*DB, error) {
	// 1. Cấu hình Logger để soi câu SQL dưới terminal (Senior rất cần cái này)
	newLogger := logger.Default.LogMode(logger.Info)

	// 2. Mở kết nối bằng GORM
	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{
		Logger: newLogger,
	})
	if err != nil {
		return nil, err
	}

	// 3. Lấy instance sql.DB từ GORM để cấu hình Connection Pool
	sqlDB, err := db.DB()
	if err != nil {
		return nil, err
	}

	// Cấu hình connection pool chuẩn cho hệ thống trading
	sqlDB.SetMaxOpenConns(25)
	sqlDB.SetMaxIdleConns(5)
	sqlDB.SetConnMaxLifetime(5 * time.Minute)

	// 4. Test kết nối với timeout
	testCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	if err := sqlDB.PingContext(testCtx); err != nil {
		return nil, err
	}

	return &DB{Conn: db}, nil
}

// Close đóng kết nối database.
func (db *DB) Close() error {
	if db != nil && db.Conn != nil {
		sqlDB, err := db.Conn.DB()
		if err != nil {
			return err
		}
		return sqlDB.Close()
	}
	return nil
}