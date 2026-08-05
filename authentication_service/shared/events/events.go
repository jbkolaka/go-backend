package events

// Event Types
const (
	UserRegistered = "user.registered"
	UserVerified   = "user.verified"
	UserLoggedIn   = "user.logged_in"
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