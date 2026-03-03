package config

import (
	"fmt"
	"os"

	"github.com/joho/godotenv"
)

// HTTPConfig chứa cấu hình cho HTTP API.
type HTTPConfig struct {
	Port string
}

// LoggingConfig chứa cấu hình logging cơ bản.
type LoggingConfig struct {
	Level string
}

// DBConfig chứa cấu hình kết nối MySQL.
type DBConfig struct {
	DSN string
}

// Config là cấu hình tổng thể của ứng dụng.
type Config struct {
	HTTP    HTTPConfig
	Logging LoggingConfig
	DB      DBConfig
}

// Load đọc cấu hình từ file .env trong thư mục env/ dựa trên APP_ENV.
// Mặc định dùng .env.local nếu APP_ENV không được set.
func Load() *Config {
	// Xác định môi trường (local, dev, staging, production)
	env := getenv("APP_ENV", "local")
	envFile := fmt.Sprintf("env/.env.%s", env)

	// Load file .env tương ứng
	if err := godotenv.Load(envFile); err != nil {
		// Nếu không tìm thấy file .env, vẫn tiếp tục (dùng ENV hoặc default)
		fmt.Printf("Warning: không tìm thấy file %s, sử dụng ENV hoặc giá trị mặc định\n", envFile)
	}

	httpPort := getenv("HTTP_PORT", ":8080")
	logLevel := getenv("LOG_LEVEL", "debug")
	dbDSN := getenv("DB_DSN", "trading:trading@tcp(localhost:3306)/trading?charset=utf8mb4&parseTime=True&loc=Local")

	return &Config{
		HTTP: HTTPConfig{
			Port: httpPort,
		},
		Logging: LoggingConfig{
			Level: logLevel,
		},
		DB: DBConfig{
			DSN: dbDSN,
		},
	}
}

func getenv(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

