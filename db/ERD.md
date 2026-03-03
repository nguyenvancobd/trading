# Database ERD (Entity Relationship Diagram)

Sơ đồ quan hệ giữa các bảng trong trading-backend database.

---

## 📊 Sơ đồ tổng quan (Mermaid)

```mermaid
erDiagram
    users ||--o{ orders : "has many"
    users ||--o{ trades : "buyer"
    users ||--o{ trades : "seller"
    users ||--o{ cash_balances : "has many"
    users ||--o{ positions : "has many"
    users ||--o{ balance_changes : "has many"
    users ||--o{ position_changes : "has many"
    
    symbols ||--o{ orders : "has many"
    symbols ||--o{ trades : "has many"
    symbols ||--o{ positions : "has many"
    
    orders ||--o{ trades : "buy_order"
    orders ||--o{ trades : "sell_order"
    trades ||--o{ balance_changes : "has many"
    trades ||--o{ position_changes : "has many"
    
    orders {
        bigint_unsigned id PK
        bigint_unsigned user_id FK
        varchar symbol
        varchar client_order_id
        enum side
        enum type
        decimal price
        decimal quantity
        decimal filled_quantity
        enum status
        timestamp created_at
        timestamp updated_at
    }
    
    trades {
        bigint_unsigned id PK
        bigint_unsigned buy_order_id FK
        bigint_unsigned sell_order_id FK
        varchar symbol
        decimal price
        decimal quantity
        enum taker_side
        bigint_unsigned buyer_user_id FK
        bigint_unsigned seller_user_id FK
        timestamp created_at
    }
    
    users {
        bigint_unsigned id PK
        varchar email UK
        varchar password_hash
        timestamp created_at
        timestamp updated_at
    }
    
    symbols {
        bigint_unsigned id PK
        varchar symbol UK
        varchar base_asset
        varchar quote_asset
        enum status
        timestamp created_at
        timestamp updated_at
    }
    
    cash_balances {
        bigint_unsigned id PK
        bigint_unsigned user_id FK
        varchar currency
        decimal available
        decimal locked
        timestamp updated_at
    }
    
    positions {
        bigint_unsigned id PK
        bigint_unsigned user_id FK
        varchar symbol
        decimal quantity
        decimal avg_price
        timestamp updated_at
    }
    
    position_changes {
        bigint_unsigned id PK
        bigint_unsigned user_id FK
        varchar symbol
        decimal change
        enum reason
        bigint_unsigned trade_id FK
        varchar description
        timestamp created_at
    }
    
    balance_changes {
        bigint_unsigned id PK
        bigint_unsigned user_id FK
        varchar currency
        decimal change
        enum reason
        bigint_unsigned trade_id FK
        varchar description
        timestamp created_at
    }
```

---

## 📋 Sơ đồ ASCII chi tiết

```
┌─────────────────────────────────────────────────────────────────────────┐
│                              USERS                                      │
├─────────────────────────────────────────────────────────────────────────┤
│ PK │ id                    BIGINT UNSIGNED AUTO_INCREMENT              │
│ UK │ email                 VARCHAR(255) UNIQUE                          │
│    │ password_hash         VARCHAR(255)                                │
│    │ created_at            TIMESTAMP                                   │
│    │ updated_at            TIMESTAMP                                   │
└─────────────────────────────────────────────────────────────────────────┘
         │
         │ 1:N
         ├──────────────────────────────────────────────────────────────┐
         │                                                               │
         │                                                               ▼
┌─────────────────────────────────────────────────────────────────────────┐
│                              ORDERS                                      │
├─────────────────────────────────────────────────────────────────────────┤
│ PK │ id                    BIGINT UNSIGNED AUTO_INCREMENT              │
│ FK │ user_id               BIGINT UNSIGNED → users.id                  │
│    │ symbol                VARCHAR(32)                                 │
│ UK │ client_order_id       VARCHAR(64) (UNIQUE per user)               │
│    │ side                  ENUM('BUY','SELL')                          │
│    │ type                  ENUM('LIMIT','MARKET')                      │
│    │ price                 DECIMAL(18,8)                              │
│    │ quantity              DECIMAL(18,8)                              │
│    │ filled_quantity       DECIMAL(18,8) DEFAULT 0                    │
│    │ status                ENUM('NEW','PARTIALLY_FILLED'...)          │
│    │ created_at            TIMESTAMP                                   │
│    │ updated_at            TIMESTAMP                                   │
│                                                                         │
│ INDEXES:                                                                │
│   - idx_orders_user_id                                                 │
│   - idx_orders_symbol                                                  │
│   - idx_orders_status                                                  │
│   - idx_orders_user_symbol_status (user_id, symbol, status)          │
│   - idx_orders_created_at                                              │
└─────────────────────────────────────────────────────────────────────────┘
         │
         │ 1:N (buy_order_id)
         ├──────────────────────────────────────────┐
         │                                          │
         │ 1:N (sell_order_id)                      │
         │                                          ▼
┌─────────────────────────────────────────────────────────────────────────┐
│                              TRADES                                     │
├─────────────────────────────────────────────────────────────────────────┤
│ PK │ id                    BIGINT UNSIGNED AUTO_INCREMENT              │
│ FK │ buy_order_id          BIGINT UNSIGNED → orders.id                 │
│ FK │ sell_order_id         BIGINT UNSIGNED → orders.id                 │
│ FK │ buyer_user_id         BIGINT UNSIGNED → users.id                  │
│ FK │ seller_user_id        BIGINT UNSIGNED → users.id                 │
│    │ symbol                VARCHAR(32)                                 │
│    │ price                 DECIMAL(18,8)                              │
│    │ quantity              DECIMAL(18,8)                              │
│    │ taker_side            ENUM('BUY','SELL')                         │
│    │ created_at            TIMESTAMP                                   │
│                                                                         │
│ INDEXES:                                                                │
│   - idx_trades_buy_order_id                                            │
│   - idx_trades_sell_order_id                                           │
│   - idx_trades_buyer_user_id                                           │
│   - idx_trades_seller_user_id                                          │
│   - idx_trades_symbol                                                  │
│   - idx_trades_created_at                                              │
│   - idx_trades_buyer_created (buyer_user_id, created_at)              │
│   - idx_trades_seller_created (seller_user_id, created_at)             │
└─────────────────────────────────────────────────────────────────────────┘

┌─────────────────────────────────────────────────────────────────────────┐
│                              SYMBOLS                                     │
├─────────────────────────────────────────────────────────────────────────┤
│ PK │ id                    BIGINT UNSIGNED AUTO_INCREMENT              │
│ UK │ symbol                VARCHAR(32) UNIQUE                          │
│    │ base_asset            VARCHAR(16)                                │
│    │ quote_asset           VARCHAR(16)                                │
│    │ status                ENUM('ACTIVE','INACTIVE')                  │
│    │ created_at            TIMESTAMP                                   │
│    │ updated_at            TIMESTAMP                                   │
└─────────────────────────────────────────────────────────────────────────┘
         │
         │ (logical relationship via symbol string)
         │
         │ orders.symbol ──────┐
         │ trades.symbol ──────┤
         │ positions.symbol ───┘

┌─────────────────────────────────────────────────────────────────────────┐
│                              USERS                                      │
├─────────────────────────────────────────────────────────────────────────┤
│ PK │ id                    BIGINT UNSIGNED AUTO_INCREMENT              │
│ UK │ email                 VARCHAR(255) UNIQUE                          │
│    │ password_hash         VARCHAR(255)                                │
│    │ created_at            TIMESTAMP                                   │
│    │ updated_at            TIMESTAMP                                   │
└─────────────────────────────────────────────────────────────────────────┘
         │
         │ 1:N
         ├──────────────────────────────────────────────────────────────┐
         │                                                               │
         │                                                               ▼
┌─────────────────────────────────────────────────────────────────────────┐
│                         CASH_BALANCES                                    │
├─────────────────────────────────────────────────────────────────────────┤
│ PK │ id                    BIGINT UNSIGNED AUTO_INCREMENT              │
│ FK │ user_id               BIGINT UNSIGNED → users.id                  │
│ UK │ currency              VARCHAR(16) (UNIQUE per user)               │
│    │ available             DECIMAL(18,8) DEFAULT 0                    │
│    │ locked                DECIMAL(18,8) DEFAULT 0                    │
│    │ updated_at            TIMESTAMP                                   │
│                                                                         │
│ UNIQUE: (user_id, currency)                                             │
│ INDEXES:                                                                │
│   - idx_cash_balances_user_id                                          │
└─────────────────────────────────────────────────────────────────────────┘

┌─────────────────────────────────────────────────────────────────────────┐
│                              USERS                                      │
├─────────────────────────────────────────────────────────────────────────┤
│ PK │ id                    BIGINT UNSIGNED AUTO_INCREMENT              │
│ UK │ email                 VARCHAR(255) UNIQUE                          │
│    │ password_hash         VARCHAR(255)                                │
│    │ created_at            TIMESTAMP                                   │
│    │ updated_at            TIMESTAMP                                   │
└─────────────────────────────────────────────────────────────────────────┘
         │
         │ 1:N
         ├──────────────────────────────────────────────────────────────┐
         │                                                               │
         │                                                               ▼
┌─────────────────────────────────────────────────────────────────────────┐
│                            POSITIONS                                     │
├─────────────────────────────────────────────────────────────────────────┤
│ PK │ id                    BIGINT UNSIGNED AUTO_INCREMENT              │
│ FK │ user_id               BIGINT UNSIGNED → users.id                  │
│ UK │ symbol                VARCHAR(32) (UNIQUE per user)               │
│    │ quantity              DECIMAL(18,8) DEFAULT 0                    │
│    │ avg_price             DECIMAL(18,8) NULL                        │
│    │ updated_at            TIMESTAMP                                   │
│                                                                         │
│ UNIQUE: (user_id, symbol)                                               │
│ INDEXES:                                                                │
│   - idx_positions_user_id                                               │
│   - idx_positions_symbol                                               │
└─────────────────────────────────────────────────────────────────────────┘

┌─────────────────────────────────────────────────────────────────────────┐
│                              USERS                                      │
├─────────────────────────────────────────────────────────────────────────┤
│ PK │ id                    BIGINT UNSIGNED AUTO_INCREMENT              │
│ UK │ email                 VARCHAR(255) UNIQUE                          │
│    │ password_hash         VARCHAR(255)                                │
│    │ created_at            TIMESTAMP                                   │
│    │ updated_at            TIMESTAMP                                   │
└─────────────────────────────────────────────────────────────────────────┘
         │
         │ 1:N
         ├──────────────────────────────────────────────────────────────┐
         │                                                               │
         │                                                               ▼
┌─────────────────────────────────────────────────────────────────────────┐
│                        BALANCE_CHANGES                                   │
│                         (Ledger/Audit Log)                               │
├─────────────────────────────────────────────────────────────────────────┤
│ PK │ id                    BIGINT UNSIGNED AUTO_INCREMENT              │
│ FK │ user_id               BIGINT UNSIGNED → users.id                  │
│    │ currency              VARCHAR(16)                                │
│    │ change                DECIMAL(18,8) (+ hoặc -)                   │
│    │ reason                ENUM('TRADE','DEPOSIT','WITHDRAW')        │
│ FK │ trade_id              BIGINT UNSIGNED → trades.id (NULL nếu không phải TRADE)
│    │ description           VARCHAR(255)                               │
│    │ created_at            TIMESTAMP                                   │
│                                                                         │
│ INDEXES:                                                                │
│   - idx_balance_changes_user_id                                        │
│   - idx_balance_changes_user_currency (user_id, currency)              │
│   - idx_balance_changes_reason                                         │
│   - idx_balance_changes_trade_id                                       │
│   - idx_balance_changes_created_at                                     │
└─────────────────────────────────────────────────────────────────────────┘

┌─────────────────────────────────────────────────────────────────────────┐
│                              USERS                                      │
├─────────────────────────────────────────────────────────────────────────┤
│ PK │ id                    BIGINT UNSIGNED AUTO_INCREMENT              │
│ UK │ email                 VARCHAR(255) UNIQUE                          │
│    │ password_hash         VARCHAR(255)                                │
│    │ created_at            TIMESTAMP                                   │
│    │ updated_at            TIMESTAMP                                   │
└─────────────────────────────────────────────────────────────────────────┘
         │
         │ 1:N
         ├──────────────────────────────────────────────────────────────┐
         │                                                               │
         │                                                               ▼
┌─────────────────────────────────────────────────────────────────────────┐
│                        POSITION_CHANGES                                  │
│                         (Audit Trail)                                    │
├─────────────────────────────────────────────────────────────────────────┤
│ PK │ id                    BIGINT UNSIGNED AUTO_INCREMENT              │
│ FK │ user_id               BIGINT UNSIGNED → users.id                  │
│    │ symbol                VARCHAR(32)                                 │
│    │ change                DECIMAL(18,8) (+ hoặc -)                   │
│    │ reason                ENUM('TRADE','ADJUSTMENT','TRANSFER')      │
│ FK │ trade_id              BIGINT UNSIGNED → trades.id (NULL nếu không phải TRADE)
│    │ description           VARCHAR(255)                               │
│    │ created_at            TIMESTAMP                                   │
│                                                                         │
│ INDEXES:                                                                │
│   - idx_position_changes_user_id                                       │
│   - idx_position_changes_user_symbol (user_id, symbol)                 │
│   - idx_position_changes_reason                                       │
│   - idx_position_changes_trade_id                                      │
│   - idx_position_changes_created_at                                    │
└─────────────────────────────────────────────────────────────────────────┘
```

---

## 🔗 Mối quan hệ chi tiết

### 1. Users → Orders (1:N)
- **Quan hệ**: Một user có thể có nhiều orders
- **Foreign Key**: `orders.user_id` → `users.id`
- **Cascade**: `ON DELETE RESTRICT` (không cho xóa user nếu còn orders)

### 2. Users → Trades (1:N - 2 quan hệ)
- **Quan hệ**: Một user có thể là buyer hoặc seller trong nhiều trades
- **Foreign Keys**: 
  - `trades.buyer_user_id` → `users.id`
  - `trades.seller_user_id` → `users.id`

### 3. Users → Cash Balances (1:N)
- **Quan hệ**: Một user có thể có nhiều cash balances (theo currency)
- **Foreign Key**: `cash_balances.user_id` → `users.id`
- **Unique**: `(user_id, currency)` - mỗi user chỉ có 1 balance per currency

### 4. Users → Positions (1:N)
- **Quan hệ**: Một user có thể có nhiều positions (theo symbol)
- **Foreign Key**: `positions.user_id` → `users.id`
- **Unique**: `(user_id, symbol)` - mỗi user chỉ có 1 position per symbol

### 5. Users → Balance Changes (1:N)
- **Quan hệ**: Một user có nhiều balance change records (ledger)
- **Foreign Key**: `balance_changes.user_id` → `users.id`

### 6. Users → Position Changes (1:N)
- **Quan hệ**: Một user có nhiều position change records (audit trail)
- **Foreign Key**: `position_changes.user_id` → `users.id`

### 6. Orders → Trades (1:N - 2 quan hệ)
- **Quan hệ**: Một order có thể sinh ra nhiều trades (partial fills)
- **Foreign Keys**:
  - `trades.buy_order_id` → `orders.id`
  - `trades.sell_order_id` → `orders.id`
- **Idempotency**: `orders.client_order_id` (UNIQUE per user) để tránh đặt lệnh trùng

### 7. Trades → Balance Changes (1:N)
- **Quan hệ**: Một trade có thể có nhiều balance changes (cho buyer và seller)
- **Foreign Key**: `balance_changes.trade_id` → `trades.id`

### 8. Trades → Position Changes (1:N)
- **Quan hệ**: Một trade có thể có nhiều position changes (cho buyer và seller)
- **Foreign Key**: `position_changes.trade_id` → `trades.id`

### 9. Symbols → Orders/Trades/Positions (Logical)
- **Quan hệ**: Logical relationship qua `symbol` string (không có FK trực tiếp)
- **Lý do**: Để đơn giản, dùng string thay vì FK. Sau này có thể normalize thành `symbol_id` FK
- **Trade-off**: 
  - String: Đơn giản nhưng không có referential integrity, tốn dung lượng
  - FK: Có integrity nhưng phức tạp hơn, cần JOIN

---

## 📈 Flow dữ liệu điển hình

### Flow đặt lệnh và khớp:

```
1. User đặt lệnh BUY (với client_order_id để idempotency)
   └─> INSERT vào orders (status='NEW', client_order_id='uuid-123')
       └─> UPDATE cash_balances (locked += order.quantity * order.price)
       └─> Nếu user bấm 2 lần với cùng client_order_id → Request 2 bị reject (UNIQUE constraint)

2. Matching Engine tìm lệnh SELL phù hợp
   └─> Tạo trade record
       ├─> INSERT vào trades
       ├─> UPDATE orders (filled_quantity += trade.quantity, status)
       ├─> UPDATE cash_balances (available -= trade.quantity * trade.price cho buyer)
       ├─> UPDATE cash_balances (available += trade.quantity * trade.price cho seller)
       ├─> UPDATE positions (quantity += trade.quantity cho buyer)
       ├─> UPDATE positions (quantity -= trade.quantity cho seller)
       ├─> INSERT vào balance_changes (2 records: buyer + seller)
       └─> INSERT vào position_changes (2 records: buyer + seller)
```

### Flow hủy lệnh:

```
1. User hủy order
   └─> UPDATE orders (status='CANCELED')
       └─> UPDATE cash_balances (locked -= order.quantity * order.price, available += ...)
```

---

## 🔍 Indexes quan trọng

### Performance-critical indexes:

1. **`orders`**:
   - `(user_id, symbol, status)` - Query open orders của user
   - `(user_id, created_at)` - Query order history

2. **`trades`**:
   - `(buyer_user_id, created_at)` - Query trades của user (buyer)
   - `(seller_user_id, created_at)` - Query trades của user (seller)
   - `(symbol, created_at)` - Query market trades

3. **`balance_changes`**:
   - `(user_id, currency, created_at)` - Query balance history
   - `(trade_id)` - Query changes theo trade

---

## 📝 Notes

- **Symbols**: Hiện tại dùng string relationship, có thể normalize sau thành FK nếu cần
  - String: Đơn giản, query nhanh không cần JOIN
  - FK: Có referential integrity, tối ưu dung lượng và tốc độ JOIN
- **Balance Changes**: Đây là immutable ledger - không bao giờ UPDATE/DELETE
- **Position Changes**: Tương tự balance_changes, immutable ledger cho positions
- **Positions & Cash Balances**: Là "state tables" - có thể rebuild từ balance_changes/position_changes nếu cần
- **Orders**: `client_order_id` dùng cho idempotency (tránh duplicate orders khi user bấm 2 lần)
- **Audit Trail**: Cả `balance_changes` và `position_changes` đều giúp trace lại lịch sử thay đổi

---

**Last Updated**: 2026-02-27
