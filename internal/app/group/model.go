package group

// Group represents a group in the system
type Group struct {
	ID          string `json:"id" db:"id"`
	Name        string `json:"name" db:"name"`
	Description string `json:"description" db:"description"`
	CreatedBy   string `json:"created_by" db:"created_by"`
	CreatedAt   int64  `json:"created_at" db:"created_at"` // Unix timestamp in milliseconds
	UpdatedAt   int64  `json:"updated_at" db:"updated_at"` // Unix timestamp in milliseconds
}

// GroupMember represents a user's membership in a group
type GroupMember struct {
	ID        string `json:"id" db:"id"`
	GroupID   string `json:"group_id" db:"group_id"`
	UserID    string `json:"user_id" db:"user_id"`
	Role      string `json:"role" db:"role"`             // admin, member
	CreatedAt int64  `json:"created_at" db:"created_at"` // Unix timestamp in milliseconds
	UpdatedAt int64  `json:"updated_at" db:"updated_at"` // Unix timestamp in milliseconds
}

// GroupWithMembers represents a group with its members
type GroupWithMembers struct {
	Group   *Group         `json:"group"`
	Members []*GroupMember `json:"members"`
}

// CreateGroupRequest represents the request to create a group
type CreateGroupRequest struct {
	Name        string   `json:"name"`
	Description string   `json:"description"`
	CreatedBy   string   `json:"created_by"`
	MemberIDs   []string `json:"member_ids"` // Initial members
}

// AddMemberRequest represents the request to add a member to a group
type AddMemberRequest struct {
	GroupID string `json:"group_id"`
	UserID  string `json:"user_id"`
	Role    string `json:"role"`
}
