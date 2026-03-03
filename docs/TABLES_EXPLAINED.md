# Giải thích các bảng trong Database - Dễ hiểu

## 🎯 Tổng quan

Hệ thống trading cần lưu trữ:
1. **Ai** đang giao dịch → `users`
2. **Cái gì** được giao dịch → `symbols`
3. **Lệnh** đặt mua/bán → `orders`
4. **Giao dịch** đã khớp → `trades`
5. **Số tiền** hiện có → `cash_balances`
6. **Tài sản** đang nắm giữ → `positions`
7. **Lịch sử** thay đổi số dư → `balance_changes`

---

## 📊 Chi tiết từng bảng

### 1. **users** - Bảng người dùng

**Làm gì?**
- Lưu thông tin người dùng đăng ký vào hệ thống
- Mỗi user có email, password (nếu cần auth)

**Tại sao cần?**
- Mọi thứ khác đều gắn với user: orders, trades, balances đều cần biết "của ai"
- Giống như bảng `users` trong mọi hệ thống web

**Ví dụ:**
```
id: 1, email: "user1@example.com"
id: 2, email: "user2@example.com"
```

**Quan hệ:**
- 1 user → nhiều orders (một người có thể đặt nhiều lệnh)
- 1 user → nhiều trades (một người có thể mua/bán nhiều lần)
- 1 user → nhiều cash_balances (một người có thể có nhiều loại tiền: USD, USDT...)
- 1 user → nhiều positions (một người có thể nắm giữ nhiều mã: BTCUSDT, AAPL...)

---

### 2. **symbols** - Bảng mã giao dịch

**Làm gì?**
- Lưu danh sách các mã có thể giao dịch: BTCUSDT, AAPL, ETHUSDT...
- Mỗi symbol có `base_asset` (BTC, AAPL) và `quote_asset` (USDT, USD)

**Tại sao cần?**
- Để biết mã nào đang được hỗ trợ giao dịch
- Để validate khi user đặt lệnh (không cho đặt lệnh với mã không tồn tại)
- Có thể thêm thông tin về symbol (giá min, max, status...)

**Ví dụ:**
```
id: 1, symbol: "BTCUSDT", base_asset: "BTC", quote_asset: "USDT", status: "ACTIVE"
id: 2, symbol: "AAPL", base_asset: "AAPL", quote_asset: "USD", status: "ACTIVE"
```

**Quan hệ:**
- 1 symbol → nhiều orders (nhiều người đặt lệnh cho cùng một mã)
- 1 symbol → nhiều trades (nhiều giao dịch của cùng một mã)
- 1 symbol → nhiều positions (nhiều người nắm giữ cùng một mã)

**Symbol String vs Symbol ID FK:**

**Hiện tại (dùng symbol string):**
- `orders.symbol`, `trades.symbol`, `positions.symbol` = VARCHAR(32)
- **Ưu điểm:**
  - Đơn giản, không cần JOIN với `symbols` table
  - Query nhanh (không cần JOIN)
  - Dễ đọc trong database (nhìn thấy ngay "BTCUSDT" thay vì số 1)
- **Nhược điểm:**
  - Không có referential integrity (có thể đặt lệnh với symbol không tồn tại)
  - Tốn dung lượng hơn (32 bytes vs 8 bytes cho BIGINT)
  - Khó maintain (nếu đổi tên symbol phải update nhiều bảng)

**Nếu normalize thành symbol_id FK:**
- `orders.symbol_id`, `trades.symbol_id`, `positions.symbol_id` = BIGINT FK → `symbols.id`
- **Ưu điểm:**
  - Referential integrity (không thể đặt lệnh với symbol không tồn tại)
  - Tối ưu dung lượng (8 bytes vs 32 bytes)
  - Tốc độ JOIN tốt hơn (BIGINT index nhanh hơn VARCHAR index)
  - Dễ maintain (đổi tên symbol chỉ cần update 1 bảng)
- **Nhược điểm:**
  - Phức tạp hơn (cần JOIN để lấy symbol name)
  - Query chậm hơn một chút (cần JOIN)

**Kết luận:**
- MVP: Dùng symbol string để đơn giản
- Production: Có thể normalize thành symbol_id FK để tối ưu

---

### 3. **orders** - Bảng lệnh đặt mua/bán

**Làm gì?**
- Lưu **TẤT CẢ** các lệnh user đặt: mua BTCUSDT @ $50,000, bán AAPL @ $150...
- Mỗi lệnh có: giá, số lượng, loại (LIMIT/MARKET), trạng thái (NEW/FILLED/CANCELED...)
- Có `client_order_id` để **idempotency** (tránh đặt lệnh trùng khi user bấm 2 lần)

**Tại sao cần?**
- Đây là **core** của trading system - mọi thứ bắt đầu từ đây
- Cần lưu để:
  - Matching engine biết có lệnh nào đang chờ khớp
  - User xem lại lịch sử lệnh đã đặt
  - Audit trail (ai đặt lệnh gì, khi nào)

**Idempotency với `client_order_id`:**
- Khi user đặt lệnh, client gửi kèm `client_order_id` (UUID hoặc timestamp-based ID)
- Nếu user bấm nút 2 lần do lag → 2 requests cùng `client_order_id`
- Database sẽ reject request thứ 2 (UNIQUE constraint trên `user_id, client_order_id`)
- → Tránh tạo 2 lệnh giống nhau

**Ví dụ:**
```
id: 1, user_id: 1, symbol: "BTCUSDT", client_order_id: "uuid-123", 
    side: "BUY", type: "LIMIT", price: 50000, quantity: 0.1, 
    filled_quantity: 0, status: "NEW"
→ User 1 muốn mua 0.1 BTC với giá $50,000, đang chờ khớp

id: 2, user_id: 2, symbol: "BTCUSDT", client_order_id: "uuid-456",
    side: "SELL", type: "LIMIT", price: 50000, quantity: 0.1, 
    filled_quantity: 0.1, status: "FILLED"
→ User 2 đã bán 0.1 BTC @ $50,000 và đã khớp hết

Nếu user 1 bấm nút đặt lệnh 2 lần với cùng client_order_id "uuid-123":
→ Request 1: Tạo order thành công
→ Request 2: Bị reject (UNIQUE constraint violation)
→ Tránh tạo 2 lệnh giống nhau
```

**Các trạng thái:**
- **NEW**: Lệnh mới đặt, đang chờ khớp
- **PARTIALLY_FILLED**: Đã khớp một phần (ví dụ: đặt 1 BTC, chỉ khớp được 0.5 BTC)
- **FILLED**: Đã khớp hết
- **CANCELED**: User đã hủy lệnh

**Quan hệ:**
- 1 order → nhiều trades (một lệnh có thể khớp nhiều lần - partial fill)
- 1 user → nhiều orders

---

### 4. **trades** - Bảng giao dịch đã khớp

**Làm gì?**
- Lưu mỗi lần **khớp lệnh** giữa buyer và seller
- Mỗi trade record = 1 lần khớp thành công

**Tại sao cần?**
- Để biết **ai mua của ai**, **giá bao nhiêu**, **số lượng bao nhiêu**
- Để tính toán:
  - Portfolio của user (đã mua/bán gì)
  - Số dư tiền (trừ tiền khi mua, cộng tiền khi bán)
  - Vị thế (đang nắm giữ bao nhiêu)
- Để hiển thị lịch sử giao dịch cho user

**Ví dụ:**
```
id: 1, buy_order_id: 1, sell_order_id: 2, symbol: "BTCUSDT",
    price: 50000, quantity: 0.1, buyer_user_id: 1, seller_user_id: 2
→ User 1 mua 0.1 BTC từ User 2 với giá $50,000
```

**Quan hệ:**
- 1 trade → 1 buy_order và 1 sell_order (mỗi trade liên kết với 2 orders)
- 1 trade → 1 buyer_user và 1 seller_user (mỗi trade có 2 users)
- 1 trade → nhiều balance_changes (mỗi trade tạo 2 balance changes: cho buyer và seller)

**Lưu ý:**
- Một order có thể sinh ra nhiều trades (nếu khớp từng phần)
- Ví dụ: Order mua 1 BTC có thể khớp với 3 orders bán khác nhau → 3 trade records

---

### 5. **cash_balances** - Bảng số dư tiền

**Làm gì?**
- Lưu **số tiền hiện tại** của mỗi user theo từng loại tiền (USD, USDT, VND...)
- Có 2 loại số dư:
  - **available**: Số tiền có thể dùng để đặt lệnh
  - **locked**: Số tiền đang bị khóa (đã dùng cho orders đang chờ khớp)

**Tại sao cần?**
- Để biết user có đủ tiền để đặt lệnh không
- Để tránh double-spending (không cho user đặt lệnh vượt quá số dư)
- Để hiển thị số dư cho user

**Ví dụ:**
```
id: 1, user_id: 1, currency: "USD", available: 5000, locked: 5000
→ User 1 có tổng 10,000 USD
   - 5,000 USD có thể dùng
   - 5,000 USD đang bị khóa (đã đặt lệnh mua BTC)

Sau khi lệnh khớp:
available: 0, locked: 0
→ Đã trừ hết tiền để mua BTC
```

**Quan hệ:**
- 1 user → nhiều cash_balances (một user có thể có nhiều loại tiền)
- UNIQUE (user_id, currency): Mỗi user chỉ có 1 balance per currency

**Tại sao có cả `available` và `locked`?**
- Khi user đặt lệnh mua → phải "khóa" tiền lại (locked)
- Nếu không khóa → user có thể đặt nhiều lệnh vượt quá số dư
- Khi lệnh khớp → unlocked và trừ vào available
- Khi lệnh hủy → unlocked và trả về available

---

### 6. **positions** - Bảng vị thế nắm giữ

**Làm gì?**
- Lưu **số lượng tài sản** user đang nắm giữ theo từng mã (BTCUSDT, AAPL...)
- Có `quantity` (số lượng) và `avg_price` (giá trung bình mua vào)
- Đây là **state table** - chỉ lưu trạng thái hiện tại

**Tại sao cần?**
- Để biết user đang có bao nhiêu BTC, AAPL...
- Để tính portfolio (tổng giá trị tài sản)
- Để tính lãi/lỗ sau này (so sánh avg_price với giá hiện tại)
- Để query nhanh (không cần tính toán từ trades)

**Ví dụ:**
```
id: 1, user_id: 1, symbol: "BTCUSDT", quantity: 0.5, avg_price: 50000
→ User 1 đang nắm giữ 0.5 BTC, mua vào với giá trung bình $50,000

User bán 0.2 BTC:
quantity: 0.3, avg_price: 50000 (vẫn giữ nguyên)
→ Còn lại 0.3 BTC
```

**Quan hệ:**
- 1 user → nhiều positions (một user có thể nắm giữ nhiều mã)
- UNIQUE (user_id, symbol): Mỗi user chỉ có 1 position per symbol

**Tại sao cần `avg_price`?**
- Để tính lãi/lỗ sau này
- Ví dụ: Mua 0.5 BTC @ $50,000, giá hiện tại $60,000
- Lãi chưa thực hiện = (60,000 - 50,000) * 0.5 = $5,000

**Lưu ý về Audit Trail:**
- `positions` chỉ có `updated_at` - không biết **tại sao** position thay đổi
- Nếu cần kiểm tra "tại sao user có 100 cổ phiếu VNM vào ngày đó?" → cần xem `position_changes`
- Xem bảng `position_changes` bên dưới để biết thêm

---

### 8. **position_changes** - Bảng lịch sử thay đổi vị thế (Audit Trail)

**Làm gì?**
- Lưu **MỌI** thay đổi số lượng nắm giữ: tăng (+), giảm (-)
- Tương tự `balance_changes` nhưng cho positions thay vì cash

**Tại sao cần?**
- **Audit trail**: Biết được tại sao position thay đổi (do trade? adjustment? transfer?)
- **Rebuild position**: Nếu `positions` bị sai, có thể tính lại từ `position_changes`
- **Transparency**: User có thể xem lịch sử mọi thay đổi vị thế
- **Debugging**: Khi có bug, có thể trace lại từng thay đổi

**Ví dụ:**
```
id: 1, user_id: 1, symbol: "BTCUSDT", amount: +0.1, reason: "TRADE", 
    trade_id: 1, description: "Mua BTCUSDT"
→ User 1 tăng 0.1 BTC do mua

id: 2, user_id: 1, symbol: "BTCUSDT", amount: -0.05, reason: "TRADE",
    trade_id: 2, description: "Bán BTCUSDT"
→ User 1 giảm 0.05 BTC do bán

id: 3, user_id: 1, symbol: "VNM", amount: +100, reason: "ADJUSTMENT",
    description: "Điều chỉnh do lỗi hệ thống"
→ User 1 tăng 100 cổ VNM do điều chỉnh
```

**Quan hệ:**
- 1 user → nhiều position_changes (một user có nhiều thay đổi vị thế)
- 1 trade → nhiều position_changes (mỗi trade tạo 2 changes: cho buyer và seller)

**Tại sao cần cả `positions` và `position_changes`?**
- `positions`: **State hiện tại** - số lượng hiện tại (để query nhanh)
- `position_changes`: **History** - lịch sử thay đổi (để audit, rebuild)

**Ví dụ rebuild:**
```
User có position_changes cho BTCUSDT:
+0.1 (TRADE - mua)
-0.05 (TRADE - bán)
+0.2 (TRADE - mua)

Tổng = 0.1 - 0.05 + 0.2 = 0.25 BTC
→ Có thể rebuild lại positions từ position_changes
```

---

### 7. **balance_changes** - Bảng lịch sử thay đổi số dư (Ledger)

**Làm gì?**
- Lưu **MỌI** thay đổi số dư: tăng (+), giảm (-)
- Giống như "sổ cái" trong kế toán - ghi lại từng giao dịch

**Tại sao cần?**
- **Audit trail**: Biết được tại sao số dư thay đổi (do trade? deposit? withdraw?)
- **Rebuild balance**: Nếu `cash_balances` bị sai, có thể tính lại từ `balance_changes`
- **Transparency**: User có thể xem lịch sử mọi thay đổi số dư
- **Debugging**: Khi có bug, có thể trace lại từng thay đổi

**Ví dụ:**
```
id: 1, user_id: 1, currency: "USD", amount: -5000, reason: "TRADE", 
    trade_id: 1, description: "Mua BTCUSDT"
→ User 1 trừ 5,000 USD do mua BTC

id: 2, user_id: 1, currency: "USD", amount: +10000, reason: "DEPOSIT",
    description: "Nạp tiền vào tài khoản"
→ User 1 cộng 10,000 USD do nạp tiền
```

**Quan hệ:**
- 1 user → nhiều balance_changes (một user có nhiều thay đổi số dư)
- 1 trade → nhiều balance_changes (mỗi trade tạo 2 changes: cho buyer và seller)

**Tại sao cần cả `cash_balances` và `balance_changes`?**
- `cash_balances`: **State hiện tại** - số dư hiện tại (để query nhanh)
- `balance_changes`: **History** - lịch sử thay đổi (để audit, rebuild)

**Ví dụ rebuild:**
```
User có balance_changes:
+10000 (DEPOSIT)
-5000 (TRADE)
+2000 (TRADE - bán BTC)

Tổng = 10000 - 5000 + 2000 = 7000 USD
→ Có thể rebuild lại cash_balances từ balance_changes
```

---

## 🔄 Flow tổng thể - Tại sao cần tất cả các bảng?

### Scenario: User đặt lệnh mua BTC

```
1. User đặt lệnh: BUY BTCUSDT @ $50,000, quantity = 0.1 BTC
   → INSERT vào orders (status = NEW)
   → UPDATE cash_balances (locked += 5000 USD)
   → INSERT vào balance_changes (amount = -5000, reason = TRADE, nhưng chưa có trade_id)

2. Matching Engine tìm lệnh SELL phù hợp
   → Tìm thấy lệnh SELL của User 2

3. Tạo trade record
   → INSERT vào trades (buy_order_id, sell_order_id, price, quantity...)

4. Update orders
   → UPDATE orders (filled_quantity = 0.1, status = FILLED)
   → UPDATE orders của seller (filled_quantity = 0.1, status = FILLED)

5. Update cash_balances
   → Buyer: available -= 5000, locked -= 5000
   → Seller: available += 5000

6. Update positions
   → Buyer: quantity += 0.1 BTC, avg_price = 50000
   → Seller: quantity -= 0.1 BTC

7. Update balance_changes
   → INSERT balance_changes cho buyer (amount = -5000, trade_id = 1)
   → INSERT balance_changes cho seller (amount = +5000, trade_id = 1)
```

**Tại sao cần tất cả các bảng?**
- **orders**: Biết lệnh nào đang chờ khớp
- **trades**: Biết giao dịch nào đã khớp
- **cash_balances**: Biết số tiền hiện tại (để check khi đặt lệnh tiếp)
- **positions**: Biết đang nắm giữ bao nhiêu BTC (để hiển thị portfolio)
- **balance_changes**: Ghi lại mọi thay đổi (để audit, rebuild)

---

## 💡 Tóm tắt - Tại sao có từng bảng?

| Bảng | Mục đích | Tại sao cần |
|------|----------|-------------|
| **users** | Ai đang giao dịch | Mọi thứ đều gắn với user |
| **symbols** | Mã nào được giao dịch | Validate và quản lý mã giao dịch |
| **orders** | Lệnh đặt mua/bán | Core của trading - matching engine cần biết lệnh nào đang chờ |
| **trades** | Giao dịch đã khớp | Ghi lại mỗi lần khớp, để tính portfolio và số dư |
| **cash_balances** | Số tiền hiện tại | Check số dư khi đặt lệnh, hiển thị cho user |
| **positions** | Tài sản đang nắm giữ | Hiển thị portfolio, tính lãi/lỗ |
| **balance_changes** | Lịch sử thay đổi số dư | Audit trail, rebuild balance nếu cần |
| **position_changes** | Lịch sử thay đổi vị thế | Audit trail, rebuild position nếu cần |

---

## 🎯 Câu hỏi thường gặp trong phỏng vấn

### "Tại sao có cả `cash_balances` và `balance_changes`?"

**Trả lời:**
- `cash_balances`: State hiện tại - để query nhanh số dư hiện tại
- `balance_changes`: History - để audit, rebuild, transparency
- Pattern này gọi là "Event Sourcing" hoặc "Ledger Pattern"
- Nếu `cash_balances` bị sai, có thể rebuild từ `balance_changes`

### "Tại sao `orders` và `trades` tách riêng?"

**Trả lời:**
- `orders`: Lệnh đặt (có thể chưa khớp, hoặc khớp một phần)
- `trades`: Giao dịch đã khớp (mỗi lần khớp = 1 trade record)
- 1 order có thể sinh ra nhiều trades (nếu khớp từng phần)
- Tách riêng để query và tính toán dễ hơn

### "Tại sao có `available` và `locked` trong `cash_balances`?"

**Trả lời:**
- `available`: Số tiền có thể dùng để đặt lệnh mới
- `locked`: Số tiền đang bị khóa cho orders đang chờ khớp
- Khi đặt lệnh → khóa tiền (locked) để tránh double-spending
- Khi lệnh khớp hoặc hủy → unlock và trừ/cộng vào available

### "Tại sao cần `client_order_id` trong orders?"

**Trả lời:**
- **Idempotency**: Tránh đặt lệnh trùng khi user bấm nút 2 lần do lag
- Client gửi kèm `client_order_id` (UUID) khi đặt lệnh
- Database có UNIQUE constraint trên `(user_id, client_order_id)`
- Nếu request thứ 2 có cùng `client_order_id` → bị reject
- → Đảm bảo mỗi lệnh chỉ được tạo 1 lần

### "Tại sao cần cả `positions` và `position_changes`?"

**Trả lời:**
- `positions`: State hiện tại - số lượng hiện tại (để query nhanh)
- `position_changes`: History - lịch sử thay đổi (để audit, rebuild)
- Tương tự pattern `cash_balances` và `balance_changes`
- Nếu `positions` bị sai, có thể rebuild từ `position_changes`
- Giúp trace lại "tại sao user có 100 cổ VNM vào ngày đó?"

### "Tại sao dùng symbol string thay vì symbol_id FK?"

**Trả lời:**
- **MVP**: Dùng string để đơn giản, query nhanh không cần JOIN
- **Trade-off**: 
  - String: Đơn giản nhưng không có referential integrity, tốn dung lượng
  - FK: Có integrity nhưng phức tạp hơn, cần JOIN
- **Production**: Có thể normalize sau thành `symbol_id` FK để tối ưu

---

**Last Updated**: 2026-02-27
