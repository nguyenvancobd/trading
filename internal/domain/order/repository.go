package order
import (
	context "context"
	"time"
	"github.com/shopspring/decimal"
)
// Repository định nghĩa các hành vi cần có cho lưu trữ Order.
// Hạ tầng (MySQL, in-memory, v.v.) sẽ implement interface này.
type Repository interface {
	Create(ctx context.Context, o *Order) error
	Save(ctx context.Context, o *Order) error
	FindByID(ctx context.Context, id int64) (*Order, error)
	FindByUserID(ctx context.Context, userID int64) ([]Order, error)
	FindBySymbol(ctx context.Context, symbol string) ([]Order, error)
	FindByClientOrderID(ctx context.Context, clientOrderID string) (*Order, error)
	FindByStatus(ctx context.Context, status Status) ([]Order, error)
	FindByType(ctx context.Context, t Type) ([]Order, error)
	FindByPrice(ctx context.Context, price decimal.Decimal, side Side) ([]Order, error)
	FindByQuantity(ctx context.Context, quantity decimal.Decimal, side Side) ([]Order, error)
	FindByCreatedAt(ctx context.Context, createdAt time.Time) ([]Order, error)
	FindByUpdatedAt(ctx context.Context, updatedAt time.Time) ([]Order, error)
}

