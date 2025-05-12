package domain

// FollowRelation represents follow relationship data
type FollowRelation struct {
	// The user being followed
	Followee int64
	// The user who follows
	Follower int64
}

// FollowStatistics represents follow statistics
type FollowStatistics struct {
	// Number of followers
	Followers int64
	// Number of users being followed
	Followees int64
}
