package models

import (
	"database/sql"
	"time"

	"github.com/google/uuid"
)

// ContentType represents the type of content in a post
type ContentType string

const (
	ContentTypeText  ContentType = "text"
	ContentTypeImage ContentType = "image"
	ContentTypePoll  ContentType = "poll"
)

// Post represents a user post
type Post struct {
	ID          uuid.UUID      `db:"id" json:"id"`
	UserID      uuid.UUID      `db:"user_id" json:"userId"`
	Title       string         `db:"title" json:"title"`
	ContentType ContentType    `db:"content_type" json:"contentType"`
	TextContent sql.NullString `db:"text_content" json:"textContent,omitempty"`
	CreatedAt   time.Time      `db:"created_at" json:"createdAt"`
	UpdatedAt   time.Time      `db:"updated_at" json:"updatedAt"`
	UpVotes     int            `db:"up_votes" json:"upVotes"`
	DownVotes   int            `db:"down_votes" json:"downVotes"`
}

// PostImage represents an image attached to a post
type PostImage struct {
	ID        uuid.UUID `db:"id" json:"id"`
	PostID    uuid.UUID `db:"post_id" json:"postId"`
	ImageURL  string    `db:"image_url" json:"imageUrl"`
	Caption   string    `db:"caption" json:"caption,omitempty"`
	CreatedAt time.Time `db:"created_at" json:"createdAt"`
}

// PostPoll represents a poll attached to a post
type PostPoll struct {
	ID        uuid.UUID `db:"id" json:"id"`
	PostID    uuid.UUID `db:"post_id" json:"postId"`
	Question  string    `db:"question" json:"question"`
	CreatedAt time.Time `db:"created_at" json:"createdAt"`
	ExpiresAt time.Time `db:"expires_at" json:"expiresAt"`
}

// PollOption represents an option in a poll
type PollOption struct {
	ID        uuid.UUID `db:"id" json:"id"`
	PollID    uuid.UUID `db:"poll_id" json:"pollId"`
	Text      string    `db:"text" json:"text"`
	VoteCount int       `db:"vote_count" json:"voteCount"`
}

// PostTag represents a tag associated with a post
type PostTag struct {
	PostID uuid.UUID `db:"post_id" json:"postId"`
	TagID  uuid.UUID `db:"tag_id" json:"tagId"`
}

// TagVisibility defines the visibility of a tag
type TagVisibility string

const (
	TagVisibilityPublic  TagVisibility = "public"  // Visible to everyone
	TagVisibilityPrivate TagVisibility = "private" // Visible only to the creator
)

// Tag represents a category tag
type Tag struct {
	ID          uuid.UUID     `db:"id" json:"id"`
	Name        string        `db:"name" json:"name"`
	Description string        `db:"description" json:"description"`
	CreatorID   uuid.UUID     `db:"creator_id" json:"creatorId,omitempty"` // User who created this tag
	Visibility  TagVisibility `db:"visibility" json:"visibility"`           // Tag visibility
	CreatedAt   time.Time     `db:"created_at" json:"createdAt"`
}

// Vote represents a user's vote on a post
type Vote struct {
	ID        uuid.UUID `db:"id" json:"id"`
	PostID    uuid.UUID `db:"post_id" json:"postId"`
	UserID    uuid.UUID `db:"user_id" json:"userId"`
	IsUpvote  bool      `db:"is_upvote" json:"isUpvote"`
	CreatedAt time.Time `db:"created_at" json:"createdAt"`
}

// PollVote represents a user's vote on a poll option
type PollVote struct {
	ID           uuid.UUID `db:"id" json:"id"`
	PollID       uuid.UUID `db:"poll_id" json:"pollId"`
	PollOptionID uuid.UUID `db:"poll_option_id" json:"pollOptionId"`
	UserID       uuid.UUID `db:"user_id" json:"userId"`
	CreatedAt    time.Time `db:"created_at" json:"createdAt"`
}

// CreatePostRequest represents the request to create a new post
type CreatePostRequest struct {
	Title       string      `json:"title" binding:"required"`
	ContentType ContentType `json:"contentType" binding:"required"`
	TextContent string      `json:"textContent,omitempty"`
	Tags        []string    `json:"tags,omitempty"`
	Images      []struct {
		ImageURL string `json:"imageUrl"`
		Caption  string `json:"caption,omitempty"`
	} `json:"images,omitempty"`
	Poll *struct {
		Question  string   `json:"question" binding:"required_if=ContentType poll"`
		Options   []string `json:"options" binding:"required_if=ContentType poll,min=2"`
		ExpiresAt string   `json:"expiresAt,omitempty"`
	} `json:"poll,omitempty"`
}

// PostResponse represents the response for a post
type PostResponse struct {
	ID          uuid.UUID      `json:"id"`
	UserID      uuid.UUID      `json:"userId"`
	Title       string         `json:"title"`
	ContentType ContentType    `json:"contentType"`
	TextContent string         `json:"textContent,omitempty"`
	Images      []PostImage    `json:"images,omitempty"`
	Poll        *PostPollFull  `json:"poll,omitempty"`
	Tags        []Tag          `json:"tags,omitempty"`
	CreatedAt   time.Time      `json:"createdAt"`
	UpdatedAt   time.Time      `json:"updatedAt"`
	UpVotes     int            `json:"upVotes"`
	DownVotes   int            `json:"downVotes"`
	UserVote    *Vote          `json:"userVote,omitempty"`
}

// PostPollFull represents a poll with its options
type PostPollFull struct {
	PostPoll
	Options []PollOption `json:"options"`
}

// VoteRequest represents the request to vote on a post
type VoteRequest struct {
	IsUpvote bool `json:"isUpvote" binding:"required"`
}

// PollVoteRequest represents the request to vote on a poll option
type PollVoteRequest struct {
	OptionID uuid.UUID `json:"optionId" binding:"required"`
}
