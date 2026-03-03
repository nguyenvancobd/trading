package order

import (
	context "context"
	domorder "github.com/nguyenvancobd/trading-backend/internal/domain/order"
)

// Service chứa các use case liên quan đến Order.
type Service struct {
	repo domorder.Repository
}

// NewService tạo service Order mới.
func NewService(repo domorder.Repository) *Service {
	return &Service{repo: repo}
}

// PlaceOrder là use case đơn giản: ghi nhận lệnh mới.
// Hiện tại chỉ là skeleton để minh hoạ flow.
func (s *Service) PlaceOrder(ctx context.Context, o *domorder.Order) error {
	return s.repo.Create(ctx, o)
}

