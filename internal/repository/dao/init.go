package dao

import (
	"github.com/inannan423/leaforum/internal/repository/dao/article"
	"gorm.io/gorm"
)

func InitTables(db *gorm.DB) error {
	return db.AutoMigrate(&User{}, &article.Article{}, &article.PublishArticle{},
		&Interaction{}, &UserLikeBiz{}, &UserCollectionBiz{}, &Collection{}, &Payment{}, &Reward{}, &Comment{},
		&FollowRelation{}, &FollowStatistics{}, &FeedEvent{})
}
