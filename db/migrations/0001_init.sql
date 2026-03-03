-- Initial schema for trading-backend (MySQL)
-- Migration: 0001_init.sql
-- Mô tả: Tạo các bảng cơ bản cho trading system

-- ============================================
-- 1. Users
-- ============================================
CREATE TABLE IF NOT EXISTS users (
  id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  email VARCHAR(191) NOT NULL UNIQUE COMMENT 'Email tối đa 191 ký tự để tránh lỗi index length',
  password_hash VARCHAR(255) NULL COMMENT 'Nếu dùng auth nội bộ',
  created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
  updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  PRIMARY KEY (id),
  KEY idx_users_email (email)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- ============================================
-- 2. Symbols (Instruments) - Đơn giản hóa
-- ============================================
CREATE TABLE IF NOT EXISTS symbols (
  id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  symbol VARCHAR(32) NOT NULL UNIQUE COMMENT 'VD: BTCUSDT, AAPL, ETHUSDT',
  base_asset VARCHAR(16) NOT NULL COMMENT 'VD: BTC, AAPL, ETH',
  quote_asset VARCHAR(16) NOT NULL COMMENT 'VD: USDT, USD',
  status ENUM('ACTIVE', 'INACTIVE') NOT NULL DEFAULT 'ACTIVE' COMMENT 'ACTIVE = có thể giao dịch, INACTIVE = tạm ngưng',
  created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
  updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  PRIMARY KEY (id),
  UNIQUE KEY uk_symbols_symbol (symbol),
  KEY idx_symbols_status (status)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- ============================================
-- 3. Orders - Đơn giản hóa
-- ============================================
CREATE TABLE IF NOT EXISTS orders (
  id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  user_id BIGINT UNSIGNED NOT NULL,
  symbol VARCHAR(32) NOT NULL COMMENT 'Mã giao dịch: BTCUSDT, AAPL, ...',
  client_order_id VARCHAR(64) NULL COMMENT 'ID từ client, dùng cho idempotency (tránh đặt lệnh trùng khi user bấm 2 lần)',
  side ENUM('BUY', 'SELL') NOT NULL COMMENT 'BUY = mua, SELL = bán',
  type ENUM('LIMIT', 'MARKET') NOT NULL DEFAULT 'LIMIT' COMMENT 'LIMIT = đặt giá cụ thể, MARKET = khớp ngay giá thị trường',
  price DECIMAL(18,8) NOT NULL COMMENT 'Giá đặt lệnh (với LIMIT order)',
  quantity DECIMAL(18,8) NOT NULL COMMENT 'Số lượng muốn mua/bán',
  filled_quantity DECIMAL(18,8) NOT NULL DEFAULT 0 COMMENT 'Số lượng đã khớp được',
  status ENUM('NEW', 'PARTIALLY_FILLED', 'FILLED', 'CANCELED') NOT NULL DEFAULT 'NEW' COMMENT 'NEW=chờ khớp, PARTIALLY_FILLED=khớp một phần, FILLED=khớp hết, CANCELED=đã hủy',
  created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
  updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  PRIMARY KEY (id),
  UNIQUE KEY uk_orders_client_order_id (user_id, client_order_id) COMMENT 'Idempotency: mỗi user không thể đặt 2 lệnh với cùng client_order_id',
  KEY idx_orders_user_id (user_id),
  KEY idx_orders_symbol (symbol),
  KEY idx_orders_status (status),
  KEY idx_orders_user_symbol_status (user_id, symbol, status) COMMENT 'Tìm các lệnh đang chờ khớp',
  KEY idx_orders_created_at (created_at),
  CONSTRAINT fk_orders_users FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE RESTRICT
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- ============================================
-- 4. Trades
-- ============================================
CREATE TABLE IF NOT EXISTS trades (
  id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  buy_order_id BIGINT UNSIGNED NOT NULL,
  sell_order_id BIGINT UNSIGNED NOT NULL,
  symbol VARCHAR(32) NOT NULL,
  price DECIMAL(18,8) NOT NULL COMMENT 'Giá khớp',
  quantity DECIMAL(18,8) NOT NULL COMMENT 'Số lượng khớp',
  taker_side ENUM('BUY', 'SELL') NOT NULL COMMENT 'Bên nào là taker (aggressive)',
  buyer_user_id BIGINT UNSIGNED NOT NULL,
  seller_user_id BIGINT UNSIGNED NOT NULL,
  created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
  PRIMARY KEY (id),
  KEY idx_trades_buy_order_id (buy_order_id),
  KEY idx_trades_sell_order_id (sell_order_id),
  KEY idx_trades_buyer_user_id (buyer_user_id),
  KEY idx_trades_seller_user_id (seller_user_id),
  KEY idx_trades_symbol (symbol),
  KEY idx_trades_created_at (created_at),
  KEY idx_trades_buyer_created (buyer_user_id, created_at),
  KEY idx_trades_seller_created (seller_user_id, created_at),
  CONSTRAINT fk_trades_buy_order FOREIGN KEY (buy_order_id) REFERENCES orders(id) ON DELETE RESTRICT,
  CONSTRAINT fk_trades_sell_order FOREIGN KEY (sell_order_id) REFERENCES orders(id) ON DELETE RESTRICT,
  CONSTRAINT fk_trades_buyer_user FOREIGN KEY (buyer_user_id) REFERENCES users(id) ON DELETE RESTRICT,
  CONSTRAINT fk_trades_seller_user FOREIGN KEY (seller_user_id) REFERENCES users(id) ON DELETE RESTRICT
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- ============================================
-- 5. Cash Balances
-- ============================================
CREATE TABLE IF NOT EXISTS cash_balances (
  id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  user_id BIGINT UNSIGNED NOT NULL,
  currency VARCHAR(16) NOT NULL COMMENT 'VD: USD, USDT, VND',
  available DECIMAL(18,8) NOT NULL DEFAULT 0 COMMENT 'Số dư có thể dùng',
  locked DECIMAL(18,8) NOT NULL DEFAULT 0 COMMENT 'Số dư đang bị khóa (cho open orders)',
  updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  PRIMARY KEY (id),
  UNIQUE KEY uk_cash_balances_user_currency (user_id, currency),
  KEY idx_cash_balances_user_id (user_id),
  CONSTRAINT fk_cash_balances_users FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE RESTRICT
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- ============================================
-- 6. Positions - Đơn giản hóa
-- ============================================
CREATE TABLE IF NOT EXISTS positions (
  id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  user_id BIGINT UNSIGNED NOT NULL,
  symbol VARCHAR(32) NOT NULL COMMENT 'Mã giao dịch',
  quantity DECIMAL(18,8) NOT NULL DEFAULT 0 COMMENT 'Số lượng đang nắm giữ (dương = đang có, âm = đang nợ)',
  avg_price DECIMAL(18,8) NULL COMMENT 'Giá trung bình mua vào (để tính lãi/lỗ sau)',
  updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  PRIMARY KEY (id),
  UNIQUE KEY uk_positions_user_symbol (user_id, symbol),
  KEY idx_positions_user_id (user_id),
  KEY idx_positions_symbol (symbol),
  CONSTRAINT fk_positions_users FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE RESTRICT
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- ============================================
-- 8. Position Changes (Audit Trail) - Tương tự balance_changes
-- ============================================
CREATE TABLE IF NOT EXISTS position_changes (
  id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  user_id BIGINT UNSIGNED NOT NULL,
  symbol VARCHAR(32) NOT NULL COMMENT 'Mã giao dịch',
  amount DECIMAL(18,8) NOT NULL COMMENT 'Số lượng thay đổi (+ = tăng, - = giảm)',
  reason ENUM('TRADE', 'ADJUSTMENT', 'TRANSFER') NOT NULL COMMENT 'TRADE=do giao dịch, ADJUSTMENT=điều chỉnh, TRANSFER=chuyển khoản',
  trade_id BIGINT UNSIGNED NULL COMMENT 'Nếu reason=TRADE thì link tới trades.id',
  description VARCHAR(255) NULL COMMENT 'Mô tả ngắn gọn',
  created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
  PRIMARY KEY (id),
  KEY idx_position_changes_user_id (user_id),
  KEY idx_position_changes_user_symbol (user_id, symbol),
  KEY idx_position_changes_reason (reason),
  KEY idx_position_changes_trade_id (trade_id),
  KEY idx_position_changes_created_at (created_at),
  CONSTRAINT fk_position_changes_users FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE RESTRICT,
  CONSTRAINT fk_position_changes_trade FOREIGN KEY (trade_id) REFERENCES trades(id) ON DELETE SET NULL
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- ============================================
-- 7. Balance Changes (Ledger) - Đơn giản hóa
-- ============================================
CREATE TABLE IF NOT EXISTS balance_changes (
  id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  user_id BIGINT UNSIGNED NOT NULL,
  currency VARCHAR(16) NOT NULL COMMENT 'Loại tiền: USD, USDT, VND, ...',
  amount DECIMAL(18,8) NOT NULL COMMENT 'Số tiền thay đổi (+ = tăng, - = giảm)',
  reason ENUM('TRADE', 'DEPOSIT', 'WITHDRAW') NOT NULL COMMENT 'TRADE=do giao dịch, DEPOSIT=nạp tiền, WITHDRAW=rút tiền',
  trade_id BIGINT UNSIGNED NULL COMMENT 'Nếu reason=TRADE thì link tới trades.id',
  description VARCHAR(255) NULL COMMENT 'Mô tả ngắn gọn',
  created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
  PRIMARY KEY (id),
  KEY idx_balance_changes_user_id (user_id),
  KEY idx_balance_changes_user_currency (user_id, currency),
  KEY idx_balance_changes_reason (reason),
  KEY idx_balance_changes_trade_id (trade_id),
  KEY idx_balance_changes_created_at (created_at),
  CONSTRAINT fk_balance_changes_users FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE RESTRICT,
  CONSTRAINT fk_balance_changes_trade FOREIGN KEY (trade_id) REFERENCES trades(id) ON DELETE SET NULL
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

