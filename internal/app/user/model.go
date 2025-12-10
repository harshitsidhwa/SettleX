package user

// User represents a user in the system
type User struct {
	ID        string `json:"id" db:"id"`
	Name      string `json:"name" db:"name"`
	Email     string `json:"email" db:"email"`
	CreatedAt int64  `json:"created_at" db:"created_at"` // Unix timestamp in milliseconds
	UpdatedAt int64  `json:"updated_at" db:"updated_at"` // Unix timestamp in milliseconds
}
