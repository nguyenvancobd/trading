package order
import (
	"time"
	"github.com/shopspring/decimal"
)
// Side là hướng của lệnh (mua/bán).
type Side string

const (
	SideBuy  Side = "BUY"
	SideSell Side = "SELL"
)

// Status là trạng thái của lệnh.
type Status string

const (
	StatusNew       Status = "NEW"
	StatusPartially Status = "PARTIALLY_FILLED"
	StatusFilled    Status = "FILLED"
	StatusCanceled  Status = "CANCELED"
)

type Type string
const (
    TypeLimit  Type = "LIMIT"
    TypeMarket Type = "MARKET"
)

// Order là entity domain cơ bản.
type Order struct {
	ID       int64
	UserID   int64
	Symbol   string
	ClientOrderID string
	Side     Side
	Type     Type
	Price    decimal.Decimal
	Quantity decimal.Decimal
	Status   Status
	CreatedAt time.Time
	UpdatedAt time.Time
}

