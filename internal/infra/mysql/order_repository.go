package mysql

import (
	"context"
	"errors"
	"time"
	domorder "github.com/nguyenvancobd/trading-backend/internal/domain/order"
	"gorm.io/gorm"
	"github.com/shopspring/decimal"
)

// OrderRepository implement domorder.Repository cho MySQL.
type OrderRepository struct {
	db *gorm.DB
}

// NewOrderRepository tạo repository mới dùng chung *sql.DB.
func NewOrderRepository(db *DB) *OrderRepository {
	return &OrderRepository{db: db.Conn}
}

func (r *OrderRepository) Create(ctx context.Context, o *domorder.Order) error {
	return r.db.WithContext(ctx).Create(o).Error
}

func (r *OrderRepository) Save(ctx context.Context, o *domorder.Order) error {
	return r.db.WithContext(ctx).Save(o).Error
}

func (r *OrderRepository) FindByID(ctx context.Context, id int64) (*domorder.Order, error) {
	var o domorder.Order
	if err := r.db.WithContext(ctx).Where("id = ?", id).First(&o).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &o, nil
}
func (r *OrderRepository) FindByUserID(ctx context.Context, userID int64) ([]domorder.Order, error) {
	var orders []domorder.Order
	if err := r.db.WithContext(ctx).Where("user_id = ?", userID).Find(&orders).Error; err != nil {
		return nil, err
	}
	return orders, nil
}
func (r *OrderRepository) FindBySymbol(ctx context.Context, symbol string) ([]domorder.Order, error) {
	var orders []domorder.Order
	if err := r.db.WithContext(ctx).Where("symbol = ?", symbol).Find(&orders).Error; err != nil {
		return nil, err
	}
	return orders, nil
}
func (r *OrderRepository) FindByClientOrderID(ctx context.Context, clientOrderID string) (*domorder.Order, error) {
	var o domorder.Order
	if err := r.db.WithContext(ctx).Where("client_order_id = ?", clientOrderID).First(&o).Error; err != nil {
		return nil, err
	}
	return &o, nil
}
func (r *OrderRepository) FindByStatus(ctx context.Context, status domorder.Status) ([]domorder.Order, error) {
	var orders []domorder.Order
	if err := r.db.WithContext(ctx).Where("status = ?", status).Find(&orders).Error; err != nil {
		return nil, err
	}
	return orders, nil
}
func (r *OrderRepository) FindByType(ctx context.Context, t domorder.Type) ([]domorder.Order, error) {
	var orders []domorder.Order
	if err := r.db.WithContext(ctx).Where("type = ?", t).Find(&orders).Error; err != nil {
		return nil, err
	}				
	return orders, nil
}
func (r *OrderRepository) FindByPrice(ctx context.Context, price decimal.Decimal, side domorder.Side) ([]domorder.Order, error) {
	var orders []domorder.Order
	if err := r.db.WithContext(ctx).Where("price = ?", price).Where("side = ?", side).Find(&orders).Error; err != nil {
		return nil, err
	}
	return orders, nil
}
func (r *OrderRepository) FindByQuantity(ctx context.Context, quantity decimal.Decimal, side domorder.Side) ([]domorder.Order, error) {
	var orders []domorder.Order		
	if err := r.db.WithContext(ctx).Where("quantity = ?", quantity).Where("side = ?", side).Find(&orders).Error; err != nil {
		return nil, err
	}
	return orders, nil
}
func (r *OrderRepository) FindByCreatedAt(ctx context.Context, createdAt time.Time) ([]domorder.Order, error) {
	var orders []domorder.Order
	if err := r.db.WithContext(ctx).Where("created_at = ?", createdAt).Find(&orders).Error; err != nil {
		return nil, err
	}
	return orders, nil
}

func (r *OrderRepository) FindByUpdatedAt(ctx context.Context, updatedAt time.Time) ([]domorder.Order, error) {
	var orders []domorder.Order
	if err := r.db.WithContext(ctx).Where("updated_at = ?", updatedAt).Find(&orders).Error; err != nil {
		return nil, err
	}
	return orders, nil
}			