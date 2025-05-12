package domain

// Target of the reward
type Target struct {
	Biz     string
	BizId   int64
	BizName string
	UserID  int64
}

type Reward struct {
	ID     int64
	UserID int64
	Target Target
	Amt    int64
	Status RewardStatus
	// Currency type can be introduced here in the future
}

type RewardStatus int

const (
	RewardStatusUnknown RewardStatus = iota
	RewardStatusInit
	RewardStatusPaid
	RewardStatusFailed
)

func (s Reward) Completed() bool {
	return s.Status == RewardStatusFailed || s.Status == RewardStatusPaid
}

// QR Code
type CodeURL struct {
	Rid int64
	URL string
}
