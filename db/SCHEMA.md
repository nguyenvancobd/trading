## Database schema overview

Mục tiêu của schema:
- **Lưu trữ đầy đủ vòng đời lệnh**: user đặt lệnh → vào sổ lệnh → khớp → sinh trade → cập nhật balance & position.
- **Tính được portfolio hiện tại**: số dư tiền + vị thế theo từng symbol.
- **Có thể mở rộng**: thêm phí, nhiều loại tài sản, audit log, FIX, realtime.

Migration `0001_init.sql` đã tạo đầy đủ các bảng: `users`, `symbols`, `orders`, `trades`, `cash_balances`, `positions`, `balance_changes`, `position_changes`.

---

## Bảng chính

### `users`
- **Mục đích**: thông tin user, gốc cho mọi quan hệ khác.
- **Cột chính (gợi ý)**:
  - `id` BIGINT UNSIGNED PK AUTO_INCREMENT
  - `email` VARCHAR(255) UNIQUE
  - `password_hash` VARCHAR(255) (nếu auth nội bộ)
  - `created_at`, `updated_at` TIMESTAMP

### `symbols`
- **Mục đích**: danh sách mã giao dịch (BTCUSDT, AAPL, ...).
- **Cột chính (đã đơn giản hóa)**:
  - `id` BIGINT UNSIGNED PK AUTO_INCREMENT
  - `symbol` VARCHAR(32) UNIQUE
  - `base_asset`, `quote_asset` VARCHAR(16)
  - `status` ENUM('ACTIVE', 'INACTIVE')
  - `created_at`, `updated_at` TIMESTAMP
- **Đã bỏ**: price_precision, quantity_precision, tick_size, min_quantity, min_notional (quá phức tạp cho MVP)

### `orders`
- **Mục đích**: lưu toàn bộ lệnh (kể cả đã fill/cancel).
- **Trạng thái**: đã được tạo trong `0001_init.sql`.
- **Cột chính (đã đơn giản hóa)**:
  - `id` BIGINT UNSIGNED PK AUTO_INCREMENT
  - `user_id` BIGINT UNSIGNED FK → `users.id`
  - `symbol` VARCHAR(32) (dùng string, không FK để đơn giản)
  - `client_order_id` VARCHAR(64) NULL (UNIQUE per user, dùng cho idempotency - tránh đặt lệnh trùng khi user bấm 2 lần)
  - `side` ENUM('BUY','SELL')
  - `type` ENUM('LIMIT','MARKET') (đã bỏ STOP, STOP_LIMIT)
  - `price` DECIMAL(18,8)
  - `quantity` DECIMAL(18,8)
  - `filled_quantity` DECIMAL(18,8) DEFAULT 0
  - `status` ENUM('NEW','PARTIALLY_FILLED','FILLED','CANCELED') (đã bỏ REJECTED, EXPIRED)
  - `created_at`, `updated_at` TIMESTAMP
- **Đã bỏ**: `time_in_force` (chỉ dùng GTC mặc định)

### `trades`
- **Mục đích**: mỗi lần khớp lệnh sinh 1 record trade.
- **Cột chính (gợi ý)**:
  - `id` BIGINT UNSIGNED PK AUTO_INCREMENT
  - `buy_order_id` BIGINT UNSIGNED FK → `orders.id`
  - `sell_order_id` BIGINT UNSIGNED FK → `orders.id`
  - `symbol`
  - `price` DECIMAL(18,8)
  - `quantity` DECIMAL(18,8)
  - `taker_side` ENUM('BUY','SELL')
  - `buyer_user_id`, `seller_user_id` FK → `users.id`
  - `created_at` TIMESTAMP

### `cash_balances`
- **Mục đích**: số dư tiền mặt theo user + currency.
- **Cột chính (gợi ý)**:
  - `id` BIGINT UNSIGNED PK AUTO_INCREMENT
  - `user_id` BIGINT UNSIGNED FK → `users.id`
  - `currency` VARCHAR(16)
  - `available` DECIMAL(18,8)
  - `locked` DECIMAL(18,8)
  - `updated_at` TIMESTAMP
  - UNIQUE (`user_id`, `currency`)

### `positions`
- **Mục đích**: vị thế theo symbol (spot hoặc futures).
- **Cột chính (đã đơn giản hóa)**:
  - `id` BIGINT UNSIGNED PK AUTO_INCREMENT
  - `user_id` BIGINT UNSIGNED FK → `users.id`
  - `symbol` VARCHAR(32)
  - `quantity` DECIMAL(18,8) DEFAULT 0 (số lượng nắm giữ hiện tại)
  - `avg_price` DECIMAL(18,8) NULL (giá trung bình mua vào)
  - `updated_at` TIMESTAMP
  - UNIQUE (`user_id`, `symbol`)
- **Đã bỏ**: `realized_pnl`, `unrealized_pnl` (tính sau khi cần)
- **Lưu ý**: Xem `position_changes` để audit trail (biết tại sao position thay đổi)

### `balance_changes` (ledger)
- **Mục đích**: “sổ cái” ghi lại từng thay đổi số dư (trade, deposit, withdraw).
- **Cột chính (đã đơn giản hóa)**:
  - `id` BIGINT UNSIGNED PK AUTO_INCREMENT
  - `user_id` BIGINT UNSIGNED FK → `users.id`
  - `currency` VARCHAR(16)
  - `amount` DECIMAL(18,8) (có thể âm hoặc dương)
  - `reason` ENUM('TRADE','DEPOSIT','WITHDRAW') (đã bỏ FEE, ADJUSTMENT, TRANSFER)
  - `trade_id` BIGINT UNSIGNED NULL FK → `trades.id` (nếu reason=TRADE)
  - `description` VARCHAR(255) NULL
  - `created_at` TIMESTAMP
- **Đã bỏ**: `ref_type`, `ref_id` phức tạp → chỉ dùng `trade_id` cho TRADE

---

## Quan hệ giữa các bảng

Mô tả bằng lời:
- 1 **user** có nhiều **orders**, **trades** (buyer/seller), **positions**, **cash_balances**, **balance_changes**, **position_changes**.
- 1 **symbol** có nhiều **orders**, **trades**, **positions** (logical relationship qua symbol string).
- 1 **order** có thể sinh ra 0..N **trades** (mỗi lần khớp một phần).
- 1 **trade**:
  - liên kết tới 1 **buy order** và 1 **sell order**,
  - đồng thời ảnh hưởng tới **cash_balances** và **positions** của 2 user (buyer/seller),
  - được log lại trong **balance_changes** và **position_changes**.

### `position_changes` (audit trail)
- **Mục đích**: “sổ cái” ghi lại từng thay đổi vị thế (tương tự `balance_changes` nhưng cho positions).
- **Cột chính**:
  - `id` BIGINT UNSIGNED PK AUTO_INCREMENT
  - `user_id` BIGINT UNSIGNED FK → `users.id`
  - `symbol` VARCHAR(32)
  - `amount` DECIMAL(18,8) (có thể âm hoặc dương)
  - `reason` ENUM('TRADE','ADJUSTMENT','TRANSFER')
  - `trade_id` BIGINT UNSIGNED NULL FK → `trades.id` (nếu reason=TRADE)
  - `description` VARCHAR(255) NULL
  - `created_at` TIMESTAMP
- **Tại sao cần**: `positions` chỉ có `updated_at` → không biết tại sao position thay đổi. `position_changes` giúp trace lại lịch sử (ví dụ: tại sao user có 100 cổ VNM vào ngày đó?).

---

## Sơ đồ quan hệ (ERD dạng ASCII)

```text
   users
   -----
   id (PK)
   email
   ...
      |
      | 1:N
      v
   orders
   -------
   id (PK)
   user_id (FK -> users.id)
   symbol
   side, type, tif
   price, quantity, filled_quantity
   status

   symbols
   --------
   id (PK)
   symbol (UNIQUE)
   ...

orders.symbol  -- (FK/logic) -->  symbols.symbol


   orders (buy)            orders (sell)
        |                        |
        | 1:N                    | 1:N
        \                        /
         \                      /
          v                    v
                trades
                ------
                id (PK)
                buy_order_id (FK -> orders.id)
                sell_order_id (FK -> orders.id)
                symbol
                price, quantity
                taker_side
                buyer_user_id (FK -> users.id)
                seller_user_id (FK -> users.id)


   users                     users
    | 1:N                     | 1:N
    v                         v
cash_balances             positions
-------------             ---------
user_id (FK)              user_id (FK)
currency                  symbol
available, locked         quantity, ...


   users
    | 1:N
    v
balance_changes
---------------
user_id (FK)
currency
change
reason (TRADE/DEPOSIT/WITHDRAW)
trade_id (FK -> trades.id)
description
created_at

   users
    | 1:N
    v
position_changes
----------------
user_id (FK)
symbol
change
reason (TRADE/ADJUSTMENT/TRANSFER)
trade_id (FK -> trades.id)
description
created_at
```

---

## Mapping sang domain Go

- `internal/domain/order/Order` ↔ bảng `orders` (1 entity ~ 1 row).
- `internal/domain/trade/Trade` ↔ bảng `trades` (sẽ triển khai).
- `internal/domain/portfolio/Position` ↔ bảng `positions` (sẽ triển khai).
- `internal/domain/portfolio/Balance` ↔ bảng `cash_balances` (sẽ triển khai).
- `internal/domain/portfolio/PositionChange` ↔ bảng `position_changes` (sẽ triển khai).
- `internal/domain/portfolio/BalanceChange` ↔ bảng `balance_changes` (sẽ triển khai).

Domain layer **không phụ thuộc MySQL trực tiếp**:
- Domain chỉ biết struct + interface repository.
- `internal/infra/mysql/*` implement các repository đó, map entity ↔ table.

---

## Lưu ý về Schema Design

### Idempotency với `client_order_id`
- `orders.client_order_id` (UNIQUE per user) giúp tránh đặt lệnh trùng khi user bấm nút 2 lần do lag.
- Client gửi kèm `client_order_id` (UUID) khi đặt lệnh.
- Database reject request thứ 2 nếu có cùng `client_order_id`.

### Audit Trail
- `balance_changes`: Audit trail cho cash balances (biết tại sao số dư thay đổi).
- `position_changes`: Audit trail cho positions (biết tại sao vị thế thay đổi).
- Cả 2 bảng đều có thể dùng để rebuild lại state nếu cần.

### Symbols: String vs FK
- **Hiện tại**: Dùng `symbol` string (VARCHAR) trong orders/trades/positions.
  - Ưu điểm: Đơn giản, query nhanh không cần JOIN.
  - Nhược điểm: Không có referential integrity, tốn dung lượng hơn.
- **Có thể normalize sau**: Thành `symbol_id` (BIGINT FK) để tối ưu dung lượng và tốc độ JOIN.
