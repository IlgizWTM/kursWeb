package domain

import "time"

type Post struct {
	ID          int64
	UserID      int64
	GameTitle   string
	Content     string
	LikesCount  int64
	CreatedAt   time.Time
	LikedByUser bool
}
