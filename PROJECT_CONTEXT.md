# Trading Backend - Project Context

## 📋 Tổng quan dự án

**Trading Backend** là hệ thống backend cho trading platform, được xây dựng bằng **Go** theo kiến trúc **Clean Architecture**. Dự án hỗ trợ:

- **REST API** để đặt lệnh, hủy lệnh, xem portfolio
- **Matching Engine** để khớp lệnh theo price-time priority
- **Real-time updates** qua WebSocket/Centrifugo (sẽ triển khai sau)
- **FIX Gateway** để tích hợp với các hệ thống trading bên ngoài (sẽ triển khai sau)

---

## 🏗️ Kiến trúc tổng thể

Dự án tuân theo **Clean Architecture** với các layer rõ ràng:

```
┌─────────────────────────────────────────────────────────┐
│                    cmd/api/main.go                       │
│              (Entry Point - Bootstrap)                  │
└─────────────────────────────────────────────────────────┘
                            │
                            ▼
┌─────────────────────────────────────────────────────────┐
│              internal/transport/                         │
│         (Transport Layer - Controllers/Routes)          │
│  ├── http/                                               │
│  │   ├── router.go: Đăng ký HTTP routes                │
│  │   └── handlers: Xử lý HTTP request/response         │
│  └── websocket/ (sẽ triển khai)                        │
│      ├── handler.go: WebSocket connection handler       │
│      └── hub.go: Quản lý WebSocket connections         │
└─────────────────────────────────────────────────────────┘
                            │
                            ▼
┌─────────────────────────────────────────────────────────┐
│              internal/app/                               │
│      (Application Layer - Use Cases/Services)           │
│  - order/service.go: PlaceOrder, CancelOrder...         │
│  - portfolio/service.go: GetPortfolio, GetBalances...   │
│  - engine/: Matching Engine logic                        │
└─────────────────────────────────────────────────────────┘
                            │
                            ▼
┌─────────────────────────────────────────────────────────┐
│              internal/domain/                            │
│        (Domain Layer - Entities & Interfaces)            │
│  - order/: Order entity + Repository interface          │
│  - trade/: Trade entity + Repository interface          │
│  - portfolio/: Position, Balance entities                │
└─────────────────────────────────────────────────────────┘
                            │
                            ▼
┌─────────────────────────────────────────────────────────┐
│              internal/infra/                             │
│    (Infrastructure Layer - Adapters/Implementations)    │
│  - mysql/: MySQL repository implementations              │
│  - redis/: Redis cache (sẽ triển khai)                  │
│  - centrifugo/: Real-time publisher (sẽ triển khai)     │
└─────────────────────────────────────────────────────────┘
```

### Nguyên tắc Dependency Rule

- **Domain** không phụ thuộc vào bất kỳ layer nào khác
- **App** chỉ phụ thuộc vào **Domain** (interfaces)
- **Infra** implement các interface từ **Domain**
- **Transport** phụ thuộc vào **App** và **Domain**

---

## 📁 Cấu trúc thư mục

```
trading-backend/
├── cmd/                          # Entry points
│   └── api/
│       └── main.go               # REST API + Matching Engine entry point
│
├── internal/                     # Code nội bộ (không export ra ngoài)
│   ├── config/                   # Cấu hình (load từ .env)
│   │   └── config.go
│   │
│   ├── logger/                   # Logging wrapper
│   │   └── logger.go
│   │
│   ├── domain/                   # Domain entities & interfaces
│   │   └── order/
│   │       ├── order.go          # Order entity
│   │       └── repository.go     # Repository interface
│   │
│   ├── app/                      # Application services (use cases)
│   │   └── order/
│   │       └── service.go        # PlaceOrder, CancelOrder...
│   │
│   ├── infra/                    # Infrastructure adapters
│   │   └── mysql/
│   │       ├── mysql.go          # DB connection
│   │       └── order_repository.go # MySQL implementation
│   │
│   └── transport/                # Transport layer
│       ├── http/
│       │   ├── router.go          # Gin routes & handlers
│       │   └── handlers/          # HTTP handlers (sẽ triển khai)
│       └── websocket/             # WebSocket layer (sẽ triển khai)
│           ├── handler.go        # WebSocket connection handler
│           └── hub.go            # Connection hub manager
│
├── db/
│   ├── migrations/               # SQL migration files
│   │   └── 0001_init.sql
│   └── SCHEMA.md                 # Database schema documentation
│
├── env/                          # Environment configs
│   ├── .env.local                # Local development
│   ├── .env.dev                  # Development server
│   ├── .env.staging              # Staging environment
│   └── .env.production           # Production environment
│
├── configs/                      # Config files (YAML examples)
│   └── config.example.yaml
│
├── scripts/                      # Utility scripts
│   └── setup-db.sql              # Database setup script
│
├── deploy/                       # Deployment configs
│   ├── docker-compose.yml        # Docker services (nếu dùng)
│   └── postgres/                 # Postgres init (legacy, không dùng nữa)
│
├── go.mod                        # Go module definition
├── go.sum                        # Dependency checksums
└── PROJECT_CONTEXT.md            # File này
```

---

## 🛠️ Tech Stack & Framework

### Ngôn ngữ lập trình

#### Go (Golang) 1.25+

**Tại sao chọn Go:**
- **Performance cao**: Compiled language, tốc độ gần C/C++
- **Concurrency mạnh**: Goroutines và channels phù hợp cho matching engine (xử lý nhiều order đồng thời)
- **Simple & Readable**: Syntax đơn giản, dễ maintain
- **Standard library mạnh**: `net/http`, `log/slog`, `context`, `database/sql`...
- **Static typing**: Phát hiện lỗi sớm, IDE support tốt
- **Cross-platform**: Build một lần, chạy mọi nơi (Windows, Linux, macOS)

**So sánh với các lựa chọn khác:**
- vs **Node.js**: Go nhanh hơn, memory efficient hơn, phù hợp cho CPU-intensive tasks như matching engine
- vs **Java**: Go đơn giản hơn, startup nhanh hơn, không cần JVM
- vs **Python**: Go nhanh hơn nhiều, type-safe, phù hợp cho production

---

### Web Framework

#### Gin (github.com/gin-gonic/gin)

**Tại sao chọn Gin:**
- **Performance**: Một trong những framework HTTP nhanh nhất cho Go (benchmark tốt hơn Echo, Fiber trong nhiều trường hợp)
- **Middleware support**: Dễ dàng thêm logging, CORS, auth, rate limiting...
- **JSON binding**: Tự động parse JSON request/response
- **Route grouping**: Tổ chức routes theo version (`/api/v1/...`)
- **Active community**: Phổ biến, nhiều middleware có sẵn

**Các lựa chọn khác đã xem xét:**
- **Echo**: Nhẹ hơn Gin một chút, nhưng Gin phổ biến hơn
- **Fiber**: Inspired by Express.js, nhưng Gin mature hơn
- **Chi**: Minimalist, nhưng thiếu features cần thiết
- **Standard library `net/http`**: Quá low-level, phải tự implement nhiều thứ

**Ví dụ sử dụng:**
```go
r := gin.Default()
r.GET("/ping", func(c *gin.Context) {
    c.JSON(200, gin.H{"message": "pong"})
})
r.Run(":8080")
```

---

### Database

#### MySQL 8.0+

**Tại sao chọn MySQL:**
- **Phổ biến**: Nhiều hosting provider hỗ trợ tốt
- **ACID compliance**: Đảm bảo tính nhất quán dữ liệu (quan trọng cho trading)
- **Performance**: Tốt cho read-heavy workloads (query portfolio, order history)
- **Mature**: Stable, có nhiều tool hỗ trợ (phpMyAdmin, MySQL Workbench)
- **XAMPP support**: Dễ setup local development trên Windows

**Driver: `github.com/go-sql-driver/mysql`**
- **Official driver**: Được maintain bởi Go team
- **Connection pooling**: Tự động quản lý pool connections
- **Prepared statements**: Bảo mật chống SQL injection
- **Lightweight**: Không cần ORM, dùng raw SQL hoặc `database/sql`

**So sánh với các lựa chọn khác:**
- vs **PostgreSQL**: MySQL đơn giản hơn, phù hợp cho use case này
- vs **MongoDB**: MySQL phù hợp hơn cho structured data (orders, trades có schema rõ ràng)
- vs **SQLite**: MySQL hỗ trợ concurrent writes tốt hơn (quan trọng cho matching engine)

**Ví dụ sử dụng:**
```go
db, err := sql.Open("mysql", dsn)
db.SetMaxOpenConns(25)
db.SetMaxIdleConns(5)
```

---

### Configuration Management

#### godotenv (github.com/joho/godotenv)

**Tại sao chọn godotenv:**
- **Familiar**: Giống Laravel `.env` files (dễ migrate từ PHP)
- **Simple**: Chỉ cần `godotenv.Load("env/.env.local")`
- **Flexible**: Hỗ trợ nhiều file .env cho các môi trường khác nhau
- **No dependencies**: Lightweight, không phụ thuộc vào library lớn

**Cách sử dụng:**
```go
godotenv.Load("env/.env.local")
port := os.Getenv("HTTP_PORT")
```

**Alternative đã xem xét:**
- **Viper**: Mạnh hơn nhưng phức tạp hơn, overkill cho use case này
- **envconfig**: Type-safe nhưng cần define struct, không linh hoạt bằng .env files

---

### Logging

#### log/slog (Go Standard Library)

**Tại sao chọn slog:**
- **Built-in**: Không cần dependency bên ngoài
- **Structured logging**: Hỗ trợ key-value pairs (JSON format)
- **Level support**: DEBUG, INFO, WARN, ERROR
- **Context-aware**: Có thể attach context vào log
- **Performance**: Nhanh, không overhead

**Ví dụ sử dụng:**
```go
log := slog.New(slog.NewJSONHandler(os.Stdout, nil))
log.Info("order placed", 
    slog.String("order_id", orderID),
    slog.Float64("price", price),
)
```

**Alternative đã xem xét:**
- **zap (Uber)**: Nhanh hơn một chút nhưng cần dependency, slog đủ dùng
- **logrus**: Phổ biến nhưng slog là standard library, tốt hơn về lâu dài

---

### Công nghệ sẽ triển khai sau

#### Redis

**Mục đích:**
- **Cache**: Cache orderbook snapshots, ticker data
- **Pub/Sub**: Publish real-time updates (orderbook changes, trade executions)
- **Session storage**: Lưu session nếu cần
- **Rate limiting**: Đếm số request per user/IP

**Package sẽ dùng:** `github.com/redis/go-redis/v9`

---

#### Centrifugo

**Mục đích:**
- **Real-time WebSocket**: Push updates đến client (orderbook, trades, portfolio changes)
- **Scalable**: Hỗ trợ horizontal scaling
- **Channel-based**: Tổ chức theo channels (`market:orderbook:BTCUSDT`, `user:executions:123`)

**Vị trí trong kiến trúc:**
- **`internal/infra/centrifugo/`**: Client adapter để publish messages từ Go backend
- **`internal/transport/websocket/`**: WebSocket handler (nếu dùng native WebSocket thay vì Centrifugo)
- Client (web/mobile) connect trực tiếp đến Centrifugo server hoặc WebSocket endpoint

**Integration:**
- HTTP/GRPC client để publish messages từ Go backend
- Matching engine → publish events → Centrifugo → clients

---

#### QuickFIX Go

**Mục đích:**
- **FIX Protocol**: Kết nối với các exchange/broker hỗ trợ FIX
- **Standard**: FIX là chuẩn trong ngành trading
- **Message handling**: Parse và generate FIX messages (NewOrderSingle, ExecutionReport...)

**Package:** `github.com/quickfixgo/quickfix`

---

### Development Tools

#### Go Modules

- **Dependency management**: Tự động quản lý versions
- **Vendor support**: Có thể vendor dependencies nếu cần
- **Proxy**: Sử dụng Go proxy để tải nhanh hơn

#### Git

- **Version control**: Quản lý source code
- **Branching strategy**: `main` (production), `develop` (development), feature branches

---

### Testing (Sẽ triển khai)

#### Standard Testing

- **`testing` package**: Go standard library
- **Table-driven tests**: Pattern phổ biến trong Go
- **Mock**: Có thể dùng `go.uber.org/mock` hoặc manual mocks

#### Integration Testing

- **Test containers**: Chạy MySQL container cho integration tests
- **HTTP testing**: Dùng `net/http/httptest` để test handlers

---

### Deployment (Sẽ triển khai)

#### Docker

- **Containerization**: Package ứng dụng thành Docker image
- **Multi-stage builds**: Giảm kích thước image
- **docker-compose**: Orchestrate services (API, MySQL, Redis, Centrifugo)

#### CI/CD (Sẽ triển khai)

- **GitHub Actions** hoặc **GitLab CI**: Automated testing và deployment
- **Build**: Cross-compile cho Linux
- **Deploy**: Push image lên registry, deploy lên server

---

### Monitoring & Observability (Sẽ triển khai)

#### Metrics

- **Prometheus**: Collect metrics (request rate, latency, error rate)
- **Grafana**: Visualize metrics

#### Tracing

- **OpenTelemetry**: Distributed tracing (nếu có nhiều services)

#### Logging

- **ELK Stack** hoặc **Loki**: Centralized logging

---

## 🔄 Flow chính của hệ thống

### 1. Flow đặt lệnh (Place Order)

```
Client (HTTP)
    │
    ▼
POST /api/v1/orders
    │
    ▼
HTTP Handler (internal/transport/http/)
    │  - Validate request
    │  - Map JSON → domain.Order
    │
    ▼
Order Service (internal/app/order/)
    │  - Business logic validation
    │  - Check balance, symbol...
    │
    ▼
Order Repository (internal/infra/mysql/)
    │  - Save to MySQL (orders table)
    │
    ▼
Matching Engine (internal/app/engine/) [sẽ triển khai]
    │  - Add order to orderbook
    │  - Try to match với opposite orders
    │  - Generate trades nếu match được
    │
    ▼
Trade Repository
    │  - Save trades to DB
    │
    ▼
Portfolio Service
    │  - Update positions
    │  - Update cash balances
    │
    ▼
Centrifugo Publisher [sẽ triển khai]
    │  - Publish real-time updates
    │  - Notify user về execution
```

### 2. Flow khớp lệnh (Matching Engine)

```
Order Book (in-memory, per symbol)
    │
    ├─ Bids (buy orders, sorted by price DESC, time ASC)
    └─ Asks (sell orders, sorted by price ASC, time ASC)
    
Matching Algorithm:
    1. New order arrives
    2. Check opposite side (BUY → check ASKs, SELL → check BIDs)
    3. Match theo price-time priority
    4. Generate Trade(s)
    5. Update order status (FILLED / PARTIALLY_FILLED)
    6. Update portfolio (positions + balances)
    7. Publish events (real-time updates)
```

---

## 🗄️ Database Schema

Xem chi tiết trong [`db/SCHEMA.md`](db/SCHEMA.md)

### Các bảng chính:

- **`users`**: Thông tin người dùng
- **`orders`**: Tất cả các lệnh (NEW, FILLED, CANCELED...)
- **`trades`**: Các giao dịch đã khớp
- **`cash_balances`**: Số dư tiền mặt theo currency
- **`positions`**: Vị thế nắm giữ theo symbol
- **`balance_changes`**: Ledger ghi lại mọi thay đổi số dư

---

## 🚀 Setup & Chạy dự án

### 1. Prerequisites

- Go 1.25+
- MySQL (XAMPP hoặc standalone)
- Git

### 2. Clone & Install dependencies

```bash
git clone <repo-url>
cd trading-backend
go mod download
```

### 3. Setup Database

- Mở MySQL (XAMPP Control Panel → Start MySQL)
- Tạo database và user:

```sql
CREATE DATABASE trading CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;
CREATE USER 'trading'@'localhost' IDENTIFIED BY 'trading';
GRANT ALL PRIVILEGES ON trading.* TO 'trading'@'localhost';
FLUSH PRIVILEGES;
```

- Chạy migration:

```bash
# Mở phpMyAdmin → chọn database 'trading' → tab SQL
# Copy nội dung db/migrations/0001_init.sql và chạy
```

### 4. Cấu hình Environment

Tạo file `env/.env.local`:

```env
APP_ENV=local
HTTP_PORT=:8080
LOG_LEVEL=debug
DB_DSN=trading:trading@tcp(localhost:3306)/trading?charset=utf8mb4&parseTime=True&loc=Local
```

### 5. Chạy API

```bash
# Mặc định load env/.env.local
go run ./cmd/api

# Hoặc chỉ định môi trường khác
$env:APP_ENV="dev"
go run ./cmd/api
```

### 6. Test

```bash
# Health check
curl http://localhost:8080/ping

# Response: {"message":"pong"}
```

---

## 📝 Các thành phần chính

### 1. Config (`internal/config/`)

- Load từ file `.env` trong `env/` dựa trên `APP_ENV`
- Hỗ trợ 4 môi trường: `local`, `dev`, `staging`, `production`
- Đọc từ ENV variables với fallback về giá trị mặc định

### 2. Logger (`internal/logger/`)

- Wrap `log/slog` (Go standard library)
- Output JSON format
- Configurable log level

### 3. Domain Layer (`internal/domain/`)

- **Entities**: Pure Go structs, không phụ thuộc DB/framework
- **Interfaces**: Repository interfaces định nghĩa contract

### 4. Application Layer (`internal/app/`)

- **Services**: Business logic, use cases
- **Engine**: Matching engine logic (sẽ triển khai)

### 5. Infrastructure Layer (`internal/infra/`)

- **MySQL**: Repository implementations
- **Redis**: Cache adapter (sẽ triển khai)
- **Centrifugo**: Real-time publisher (sẽ triển khai)

### 6. Transport Layer (`internal/transport/`)

- **HTTP** (`internal/transport/http/`): 
  - Gin router, handlers, middleware
  - Xử lý REST API requests (POST /orders, GET /orders...)
  
- **WebSocket** (`internal/transport/websocket/`) - Sẽ triển khai:
  - WebSocket connection handler
  - Connection hub để quản lý nhiều clients
  - Push real-time updates (orderbook changes, trade executions)
  - **Lưu ý**: Có thể dùng Centrifugo (service riêng) thay vì native WebSocket
  
- **FIX** (`internal/transport/fix/`) - Sẽ triển khai:
  - QuickFIX gateway
  - FIX message handlers

---

## 🔮 Roadmap (Sẽ triển khai)

### Phase 1: Core Trading ✅ (Đang làm)
- [x] Setup project structure
- [x] Config & Logger
- [x] Database schema
- [x] Order domain & repository
- [ ] Order HTTP handlers (POST /orders, GET /orders...)
- [ ] Matching Engine (in-memory orderbook)
- [ ] Trade generation & portfolio updates

### Phase 2: Real-time & Advanced Features
- [ ] Redis integration (cache + pub/sub)
- [ ] WebSocket implementation:
  - [ ] Option 1: Native WebSocket (`internal/transport/websocket/`)
  - [ ] Option 2: Centrifugo integration (`internal/infra/centrifugo/`)
- [ ] Order book snapshots API
- [ ] Market data endpoints
- [ ] Real-time push: orderbook updates, trade executions, portfolio changes

### Phase 3: FIX Gateway
- [ ] QuickFIX Go setup
- [ ] FIX message mapping
- [ ] FIX session management

### Phase 4: Production Ready
- [ ] Graceful shutdown
- [ ] Metrics & monitoring
- [ ] Rate limiting
- [ ] Authentication & Authorization
- [ ] API documentation (Swagger)

---

## 📚 Tài liệu liên quan

- [Database Schema](db/SCHEMA.md): Chi tiết về database schema và relationships
- [Go Clean Architecture](https://blog.cleancoder.com/uncle-bob/2012/08/13/the-clean-architecture.html): Nguyên tắc kiến trúc

---

## 👥 Liên hệ & Đóng góp

- **Author**: nguyenvancobd
- **Module**: `github.com/nguyenvancobd/trading-backend`

---

**Last Updated**: 2026-02-27
