package order

// Repository định nghĩa các hành vi cần có cho lưu trữ Order.
// Hạ tầng (Postgres, in-memory, v.v.) sẽ implement interface này.
type Repository interface {
	Save(o *Order) error
	FindByID(id string) (*Order, error)
}

