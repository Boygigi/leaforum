package domain

// User represents a user in the system.
type User struct {
	ID         int64
	Email      string
	Password   string
	CreateAt   int64
	UpdateAt   int64
	Phone      string
	WeChatInfo WechatInfo
}
