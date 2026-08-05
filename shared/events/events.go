package events

// Event Types
const (
	// User Events
	UserRegistered = "user.registered"
	UserVerified   = "user.verified"
	UserLoggedIn   = "user.logged_in"

	// Product Events
	ProductCreated = "product.created"
	ProductUpdated = "product.updated"
	ProductDeleted = "product.deleted"

	// Order Events
	OrderCreated = "order.created"
	OrderPaid    = "order.paid"
	OrderUpdated = "order.updated"

	// Payment Events
	PaymentProcessed = "payment.processed"
	PaymentFailed    = "payment.failed"
	PaymentRefunded  = "payment.refunded"
)

// User Events
type UserRegisteredEvent struct {
	UserID    int64  `json:"user_id"`
	Email     string `json:"email"`
	FirstName string `json:"first_name"`
	LastName  string `json:"last_name"`
	Timestamp string `json:"timestamp"`
}

type UserVerifiedEvent struct {
	UserID    int64  `json:"user_id"`
	Email     string `json:"email"`
	Timestamp string `json:"timestamp"`
}

type UserLoggedInEvent struct {
	UserID    int64  `json:"user_id"`
	Email     string `json:"email"`
	Timestamp string `json:"timestamp"`
}

// Product Events
type ProductCreatedEvent struct {
	ProductID   int64   `json:"product_id"`
	Name        string  `json:"name"`
	Description string  `json:"description"`
	Price       float64 `json:"price"`
	Quantity    int     `json:"quantity"`
	UserID      int64   `json:"user_id"`
	Timestamp   string  `json:"timestamp"`
}

type ProductUpdatedEvent struct {
	ProductID   int64   `json:"product_id"`
	Name        string  `json:"name"`
	Description string  `json:"description"`
	Price       float64 `json:"price"`
	Quantity    int     `json:"quantity"`
	Timestamp   string  `json:"timestamp"`
}

type ProductDeletedEvent struct {
	ProductID int64  `json:"product_id"`
	UserID    int64  `json:"user_id"`
	Timestamp string `json:"timestamp"`
}

// Order Events
type OrderCreatedEvent struct {
	OrderID    int64       `json:"order_id"`
	UserID     int64       `json:"user_id"`
	Items      []OrderItem `json:"items"`
	TotalPrice float64     `json:"total_price"`
	Status     string      `json:"status"`
	Timestamp  string      `json:"timestamp"`
}

type OrderItem struct {
	ProductID   int64   `json:"product_id"`
	ProductName string  `json:"product_name"`
	Quantity    int     `json:"quantity"`
	Price       float64 `json:"price"`
	Subtotal    float64 `json:"subtotal"`
}

type OrderPaidEvent struct {
	OrderID   int64   `json:"order_id"`
	UserID    int64   `json:"user_id"`
	Amount    float64 `json:"amount"`
	Timestamp string  `json:"timestamp"`
}

type OrderUpdatedEvent struct {
	OrderID   int64  `json:"order_id"`
	UserID    int64  `json:"user_id"`
	Status    string `json:"status"`
	Timestamp string `json:"timestamp"`
}

// Payment Events
type PaymentProcessedEvent struct {
	PaymentID     string  `json:"payment_id"`
	OrderID       int64   `json:"order_id"`
	UserID        int64   `json:"user_id"`
	Amount        float64 `json:"amount"`
	Status        string  `json:"status"`
	TransactionID string  `json:"transaction_id"`
	Timestamp     string  `json:"timestamp"`
}

type PaymentFailedEvent struct {
	PaymentID string `json:"payment_id"`
	OrderID   int64  `json:"order_id"`
	UserID    int64  `json:"user_id"`
	Reason    string `json:"reason"`
	Timestamp string `json:"timestamp"`
}

type PaymentRefundedEvent struct {
	PaymentID string  `json:"payment_id"`
	OrderID   int64   `json:"order_id"`
	UserID    int64   `json:"user_id"`
	Amount    float64 `json:"amount"`
	Timestamp string  `json:"timestamp"`
}
