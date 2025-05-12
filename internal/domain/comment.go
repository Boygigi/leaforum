package domain

import "time"

// Comment model, uses adjacency list to implement tree structure
type Comment struct {
	ID        int64     `json:"id"`
	Content   string    `json:"content"`
	UserID    int64     `json:"user_id"`
	UserName  string    `json:"user_name"`
	Biz       string    `json:"biz"`       // Business type, such as "article"
	BizID     int64     `json:"biz_id"`    // Business ID, such as article ID
	ParentID  int64     `json:"parent_id"` // Parent comment ID, root comment is 0 or -1
	RootID    int64     `json:"root_id"`   // Root comment ID, for querying the entire comment tree
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	// Optional field, used for frontend display
	Children []*Comment `json:"children,omitempty"` // List of child comments
}

// IsRootComment determines if it's a root comment
func (c *Comment) IsRootComment() bool {
	return c.ParentID <= 0
}

// CommentStatus comment status
type CommentStatus uint8

const (
	CommentStatusNormal CommentStatus = iota + 1
	CommentStatusDeleted
)
