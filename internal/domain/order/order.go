package order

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

// Order là entity domain cơ bản.
type Order struct {
	ID       string
	UserID   string
	Symbol   string
	Side     Side
	Price    float64
	Quantity float64
	Status   Status
}

