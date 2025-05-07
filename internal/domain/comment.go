package domain

import "time"

// Comment 评论模型，采用邻接表实现树形结构
type Comment struct {
	ID        int64     `json:"id"`
	Content   string    `json:"content"`
	UserID    int64     `json:"user_id"`
	UserName  string    `json:"user_name"`
	Biz       string    `json:"biz"`       // 业务类型，如"article"
	BizID     int64     `json:"biz_id"`    // 业务ID，如文章ID
	ParentID  int64     `json:"parent_id"` // 父评论ID，根评论为0或-1
	RootID    int64     `json:"root_id"`   // 根评论ID，查询整棵评论树
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	// 可选字段，用于前端展示
	Children []*Comment `json:"children,omitempty"` // 子评论列表
}

// IsRootComment 判断是否为根评论
func (c *Comment) IsRootComment() bool {
	return c.ParentID <= 0
}

// CommentStatus 评论状态
type CommentStatus uint8

const (
	CommentStatusNormal CommentStatus = iota + 1
	CommentStatusDeleted
)
