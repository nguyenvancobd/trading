package mysql

import (
	"database/sql"
	"fmt"

	domorder "github.com/nguyenvancobd/trading-backend/internal/domain/order"
)

// OrderRepository implement domorder.Repository cho MySQL.
type OrderRepository struct {
	db *sql.DB
}

// NewOrderRepository tạo repository mới dùng chung *sql.DB.
func NewOrderRepository(db *DB) *OrderRepository {
	return &OrderRepository{db: db.DB}
}

// Save lưu Order. Nếu ID rỗng thì insert, ngược lại là update đơn giản.
func (r *OrderRepository) Save(o *domorder.Order) error {
	if o.ID == "" {
		res, err := r.db.Exec(`
			INSERT INTO orders (user_id, symbol, side, price, quantity, status)
			VALUES (?, ?, ?, ?, ?, ?)
		`, o.UserID, o.Symbol, o.Side, o.Price, o.Quantity, o.Status)
		if err != nil {
			return err
		}
		id, err := res.LastInsertId()
		if err == nil {
			o.ID = fmt.Sprintf("%d", id)
		}
		return err
	}

	_, err := r.db.Exec(`
		UPDATE orders
		SET user_id = ?, symbol = ?, side = ?, price = ?, quantity = ?, status = ?
		WHERE id = ?
	`, o.UserID, o.Symbol, o.Side, o.Price, o.Quantity, o.Status, o.ID)
	return err
}

// FindByID tìm Order theo ID.
func (r *OrderRepository) FindByID(id string) (*domorder.Order, error) {
	row := r.db.QueryRow(`
		SELECT id, user_id, symbol, side, price, quantity, status
		FROM orders
		WHERE id = ?
	`, id)

	var (
		numericID int64
		o         domorder.Order
	)

	if err := row.Scan(&numericID, &o.UserID, &o.Symbol, &o.Side, &o.Price, &o.Quantity, &o.Status); err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}

	o.ID = fmt.Sprintf("%d", numericID)
	return &o, nil
}

