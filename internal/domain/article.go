package domain

type Article struct {
	ID      int64
	Title   string
	Content string
	Author  Author
	Status  ArticleStatus
}

type Author struct {
	ID   int64
	Name string
}

type ArticleStatus uint8

const (
	ArticleStatusUnknown ArticleStatus = iota
	ArticleStatusDraft
	ArticleStatusPublished
	ArticleStatusPrivate
)

// ToUint8 converts the ArticleStatus to uint8
func (a ArticleStatus) ToUint8() uint8 {
	return uint8(a)
}

// Valid checks if the ArticleStatus is valid
func (a ArticleStatus) Valid() bool {
	switch a {
	case ArticleStatusDraft, ArticleStatusPublished, ArticleStatusPrivate:
		return true
	default:
		return false
	}
}

// String returns the string representation of the ArticleStatus
func (a ArticleStatus) String() string {
	switch a {
	case ArticleStatusDraft:
		return "draft"
	case ArticleStatusPublished:
		return "published"
	case ArticleStatusPrivate:
		return "private"
	default:
		return "unknown"
	}
}
