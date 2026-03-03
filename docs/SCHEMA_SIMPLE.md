# Database Schema - Phiên bản đơn giản

## 🎯 Mục tiêu

Schema này được **đơn giản hóa** để dễ hiểu và dễ giải thích trong phỏng vấn. Bỏ các field phức tạp không cần thiết cho MVP.

---

## 📊 Các bảng chính

### 1. **users** - Người dùng
```
id, email, password_hash, created_at, updated_at
```
→ Lưu thông tin user đăng ký

---

### 2. **symbols** - Mã giao dịch
```
id, symbol (BTCUSDT, AAPL...), base_asset, quote_asset, status, created_at, updated_at
```
→ Danh sách các mã có thể giao dịch

**Đã bỏ**: price_precision, quantity_precision, tick_size, min_quantity, min_notional (quá phức tạp)

---

### 3. **orders** - Lệnh đặt mua/bán
```
id, user_id, symbol, client_order_id, side (BUY/SELL), type (LIMIT/MARKET), 
price, quantity, filled_quantity, status, created_at, updated_at
```


**Giải thích đơn giản**:
- **side**: BUY = mua, SELL = bán
- **type**: LIMIT = đặt giá cụ thể, MARKET = khớp ngay giá thị trường
- **status**: NEW = chờ khớp, PARTIALLY_FILLED = khớp một phần, FILLED = khớp hết, CANCELED = đã hủy

---

### 4. **trades** - Giao dịch đã khớp
```
id, buy_order_id, sell_order_id, symbol, price, quantity, 
taker_side, buyer_user_id, seller_user_id, created_at
```
→ Mỗi lần khớp lệnh tạo 1 record trade

**Giải thích**: Khi lệnh BUY và SELL khớp nhau → tạo trade record

---

### 5. **cash_balances** - Số dư tiền
```
id, user_id, currency, available, locked, updated_at
```
→ Số tiền user có (available = có thể dùng, locked = đang khóa cho orders)

**Giải thích**: 
- User có 1000 USD
- Đặt lệnh mua 500 USD → available = 500, locked = 500
- Khi lệnh khớp → locked = 0, available = 0

---

### 6. **positions** - Vị thế nắm giữ
```
id, user_id, symbol, quantity, avg_price, updated_at
```
→ User đang nắm giữ bao nhiêu BTCUSDT, AAPL...


**Giải thích**: 
- User mua 1 BTC @ $50,000 → quantity = 1, avg_price = 50000
- User bán 0.5 BTC → quantity = 0.5, avg_price vẫn = 50000

**Lưu ý về Audit Trail:**
- `positions` chỉ có `updated_at` → không biết tại sao position thay đổi
- Xem bảng `position_changes` để trace lại lịch sử

---

### 8. **position_changes** - Lịch sử thay đổi vị thế (Audit Trail)
```
id, user_id, symbol, amount (+/-), reason (TRADE/ADJUSTMENT/TRANSFER), 
trade_id, description, created_at
```
→ Ghi lại mọi thay đổi số lượng nắm giữ (tương tự balance_changes)

**Tại sao cần:**
- `positions` chỉ có state hiện tại → không biết tại sao thay đổi
- `position_changes` → có thể trace lại "tại sao user có 100 cổ VNM vào ngày đó?"
- Có thể rebuild `positions` từ `position_changes` nếu cần

**Ví dụ:**
```
User có position_changes cho BTCUSDT:
+0.1 (TRADE - mua)
-0.05 (TRADE - bán)
+0.2 (TRADE - mua)

Tổng = 0.1 - 0.05 + 0.2 = 0.25 BTC
→ Có thể rebuild lại positions từ position_changes
```

---

### 7. **balance_changes** - Lịch sử thay đổi số dư
```
id, user_id, currency, amount (+/-), reason (TRADE/DEPOSIT/WITHDRAW), 
trade_id, description, created_at
```
→ Ghi lại mọi thay đổi số dư (sổ cái)


---

## 🔄 Flow đơn giản

### User đặt lệnh mua:
```
1. User đặt lệnh: BUY BTCUSDT @ $50,000, quantity = 0.1 BTC
   → INSERT vào orders (status = NEW)
   → UPDATE cash_balances (locked += 5000 USD)

2. Matching Engine tìm lệnh SELL phù hợp
   → Tạo trade record
   → UPDATE orders (filled_quantity += 0.1, status = FILLED)
   → UPDATE cash_balances (available -= 5000, locked -= 5000)
   → UPDATE positions (quantity += 0.1 BTC)
   → INSERT vào balance_changes (2 records: buyer + seller)
   → INSERT vào position_changes (2 records: buyer + seller)
```

---

## 💡 Giải thích trong phỏng vấn

### Câu hỏi: "Tại sao có cả `symbol` string và `symbol_id` FK?"

**Trả lời đơn giản**:
- `symbol_id` để đảm bảo data integrity (không thể đặt lệnh với symbol không tồn tại)
- `symbol` string để query nhanh không cần JOIN (performance)
- Đây là pattern "denormalization" - trade-off giữa data integrity và performance

### Câu hỏi: "Tại sao có `balance_changes` và `cash_balances`?"

**Trả lời đơn giản**:
- `cash_balances`: State hiện tại (số dư hiện tại)
- `balance_changes`: Lịch sử (audit log, có thể rebuild lại balance nếu cần)

### Câu hỏi: "Tại sao bỏ `time_in_force`?"

**Trả lời đơn giản**:
- MVP chỉ cần GTC (Good Till Cancel) - lệnh tồn tại cho đến khi hủy
- IOC, FOK, GTX là advanced features, có thể thêm sau
- Giữ đơn giản để dễ implement và test

### Câu hỏi: "Tại sao có `client_order_id`?"

**Trả lời đơn giản**:
- **Idempotency**: Tránh đặt lệnh trùng khi user bấm nút 2 lần do lag
- Client gửi kèm `client_order_id` (UUID) khi đặt lệnh
- Database có UNIQUE constraint trên `(user_id, client_order_id)`
- Request thứ 2 với cùng `client_order_id` → bị reject
- → Đảm bảo mỗi lệnh chỉ được tạo 1 lần

### Câu hỏi: "Tại sao có cả `positions` và `position_changes`?"

**Trả lời đơn giản**:
- `positions`: State hiện tại - số lượng hiện tại (để query nhanh)
- `position_changes`: History - lịch sử thay đổi (để audit, rebuild)
- Tương tự pattern `cash_balances` và `balance_changes`
- Nếu `positions` bị sai, có thể rebuild từ `position_changes`
- Giúp trace lại "tại sao user có 100 cổ VNM vào ngày đó?"

---

## ✅ Checklist cho phỏng vấn

- [x] Hiểu rõ từng bảng làm gì
- [x] Giải thích được flow đặt lệnh → khớp → trade
- [x] Hiểu tại sao có `balance_changes` và `position_changes` (audit log)
- [x] Giải thích được `available` vs `locked` trong cash_balances
- [x] Hiểu được quan hệ 1:N giữa users → orders → trades
- [x] Giải thích được idempotency với `client_order_id`

---

**Last Updated**: 2026-02-27
