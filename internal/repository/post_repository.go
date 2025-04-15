package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"
	"github.com/noxtag/post-service/internal/models"
)

// PostRepository defines the interface for post data access
type PostRepository interface {
	CreatePost(ctx context.Context, post *models.Post) error
	GetPostByID(ctx context.Context, id uuid.UUID) (*models.Post, error)
	ListPosts(ctx context.Context, limit, offset int, tagIDs []uuid.UUID) ([]*models.Post, error)
	UpdatePost(ctx context.Context, post *models.Post) error
	DeletePost(ctx context.Context, id uuid.UUID) error
	
	// Image related methods
	AddPostImage(ctx context.Context, image *models.PostImage) error
	GetPostImages(ctx context.Context, postID uuid.UUID) ([]*models.PostImage, error)
	DeletePostImage(ctx context.Context, id uuid.UUID) error
	
	// Poll related methods
	AddPostPoll(ctx context.Context, poll *models.PostPoll, options []string) error
	GetPostPoll(ctx context.Context, postID uuid.UUID) (*models.PostPollFull, error)
	
	// Tag related methods
	AddTagToPost(ctx context.Context, postID, tagID uuid.UUID) error
	RemoveTagFromPost(ctx context.Context, postID, tagID uuid.UUID) error
	GetPostTags(ctx context.Context, postID uuid.UUID) ([]*models.Tag, error)
	
	// Vote related methods
	VotePost(ctx context.Context, vote *models.Vote) error
	GetUserVote(ctx context.Context, postID, userID uuid.UUID) (*models.Vote, error)
	
	// Poll vote related methods
	VotePoll(ctx context.Context, vote *models.PollVote) error
	GetUserPollVote(ctx context.Context, pollID, userID uuid.UUID) (*models.PollVote, error)
}

// PostgresPostRepository implements PostRepository interface
type PostgresPostRepository struct {
	db *sqlx.DB
}

// NewPostRepository creates a new post repository
func NewPostRepository(db *sqlx.DB) PostRepository {
	return &PostgresPostRepository{
		db: db,
	}
}

// CreatePost creates a new post
func (r *PostgresPostRepository) CreatePost(ctx context.Context, post *models.Post) error {
	query := `
		INSERT INTO posts (id, user_id, title, content_type, text_content, created_at, updated_at)
		VALUES (:id, :user_id, :title, :content_type, :text_content, :created_at, :updated_at)
	`
	
	if post.ID == uuid.Nil {
		post.ID = uuid.New()
	}
	
	_, err := r.db.NamedExecContext(ctx, query, post)
	if err != nil {
		return fmt.Errorf("failed to create post: %w", err)
	}
	
	return nil
}

// GetPostByID retrieves a post by ID
func (r *PostgresPostRepository) GetPostByID(ctx context.Context, id uuid.UUID) (*models.Post, error) {
	query := `
		SELECT id, user_id, title, content_type, text_content, created_at, updated_at, up_votes, down_votes
		FROM posts
		WHERE id = $1
	`
	
	var post models.Post
	err := r.db.GetContext(ctx, &post, query, id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, fmt.Errorf("post not found: %w", err)
		}
		return nil, fmt.Errorf("failed to get post: %w", err)
	}
	
	return &post, nil
}

// ListPosts retrieves a list of posts with pagination and optional tag filtering
func (r *PostgresPostRepository) ListPosts(ctx context.Context, limit, offset int, tagIDs []uuid.UUID) ([]*models.Post, error) {
	var query string
	var args []interface{}
	
	if len(tagIDs) > 0 {
		// If tagIDs are provided, filter posts by tags
		query = `
			SELECT DISTINCT p.id, p.user_id, p.title, p.content_type, p.text_content, p.created_at, p.updated_at, p.up_votes, p.down_votes
			FROM posts p
			JOIN post_tags pt ON p.id = pt.post_id
			WHERE pt.tag_id IN (?)
			ORDER BY p.created_at DESC
			LIMIT ? OFFSET ?
		`
		
		// Convert query to use positional args
		query, args, _ = sqlx.In(query, tagIDs, limit, offset)
		query = r.db.Rebind(query)
	} else {
		// If no tagIDs, return all posts
		query = `
			SELECT id, user_id, title, content_type, text_content, created_at, updated_at, up_votes, down_votes
			FROM posts
			ORDER BY created_at DESC
			LIMIT $1 OFFSET $2
		`
		args = []interface{}{limit, offset}
	}
	
	var posts []*models.Post
	err := r.db.SelectContext(ctx, &posts, query, args...)
	if err != nil {
		return nil, fmt.Errorf("failed to list posts: %w", err)
	}
	
	return posts, nil
}

// UpdatePost updates an existing post
func (r *PostgresPostRepository) UpdatePost(ctx context.Context, post *models.Post) error {
	query := `
		UPDATE posts
		SET title = :title, text_content = :text_content, updated_at = NOW()
		WHERE id = :id
	`
	
	result, err := r.db.NamedExecContext(ctx, query, post)
	if err != nil {
		return fmt.Errorf("failed to update post: %w", err)
	}
	
	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}
	
	if rowsAffected == 0 {
		return fmt.Errorf("post not found")
	}
	
	return nil
}

// DeletePost deletes a post
func (r *PostgresPostRepository) DeletePost(ctx context.Context, id uuid.UUID) error {
	query := `DELETE FROM posts WHERE id = $1`
	
	result, err := r.db.ExecContext(ctx, query, id)
	if err != nil {
		return fmt.Errorf("failed to delete post: %w", err)
	}
	
	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}
	
	if rowsAffected == 0 {
		return fmt.Errorf("post not found")
	}
	
	return nil
}

// AddPostImage adds an image to a post
func (r *PostgresPostRepository) AddPostImage(ctx context.Context, image *models.PostImage) error {
	query := `
		INSERT INTO post_images (id, post_id, image_url, caption, created_at)
		VALUES (:id, :post_id, :image_url, :caption, :created_at)
	`
	
	if image.ID == uuid.Nil {
		image.ID = uuid.New()
	}
	
	_, err := r.db.NamedExecContext(ctx, query, image)
	if err != nil {
		return fmt.Errorf("failed to add post image: %w", err)
	}
	
	return nil
}

// GetPostImages retrieves all images for a post
func (r *PostgresPostRepository) GetPostImages(ctx context.Context, postID uuid.UUID) ([]*models.PostImage, error) {
	query := `
		SELECT id, post_id, image_url, caption, created_at
		FROM post_images
		WHERE post_id = $1
		ORDER BY created_at
	`
	
	var images []*models.PostImage
	err := r.db.SelectContext(ctx, &images, query, postID)
	if err != nil {
		return nil, fmt.Errorf("failed to get post images: %w", err)
	}
	
	return images, nil
}

// DeletePostImage deletes an image from a post
func (r *PostgresPostRepository) DeletePostImage(ctx context.Context, id uuid.UUID) error {
	query := `DELETE FROM post_images WHERE id = $1`
	
	result, err := r.db.ExecContext(ctx, query, id)
	if err != nil {
		return fmt.Errorf("failed to delete post image: %w", err)
	}
	
	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}
	
	if rowsAffected == 0 {
		return fmt.Errorf("post image not found")
	}
	
	return nil
}

// AddPostPoll adds a poll to a post with options
func (r *PostgresPostRepository) AddPostPoll(ctx context.Context, poll *models.PostPoll, options []string) error {
	tx, err := r.db.BeginTxx(ctx, nil)
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %w", err)
	}
	
	// Rollback transaction on error
	defer func() {
		if err != nil {
			_ = tx.Rollback()
		}
	}()
	
	// Insert poll
	pollQuery := `
		INSERT INTO post_polls (id, post_id, question, created_at, expires_at)
		VALUES (:id, :post_id, :question, :created_at, :expires_at)
	`
	
	if poll.ID == uuid.Nil {
		poll.ID = uuid.New()
	}
	
	_, err = tx.NamedExecContext(ctx, pollQuery, poll)
	if err != nil {
		return fmt.Errorf("failed to add post poll: %w", err)
	}
	
	// Insert poll options
	for _, optionText := range options {
		optionID := uuid.New()
		optionQuery := `
			INSERT INTO poll_options (id, poll_id, text, vote_count)
			VALUES ($1, $2, $3, 0)
		`
		
		_, err = tx.ExecContext(ctx, optionQuery, optionID, poll.ID, optionText)
		if err != nil {
			return fmt.Errorf("failed to add poll option: %w", err)
		}
	}
	
	// Commit transaction
	if err = tx.Commit(); err != nil {
		return fmt.Errorf("failed to commit transaction: %w", err)
	}
	
	return nil
}

// GetPostPoll retrieves a poll with its options for a post
func (r *PostgresPostRepository) GetPostPoll(ctx context.Context, postID uuid.UUID) (*models.PostPollFull, error) {
	// Get poll
	pollQuery := `
		SELECT id, post_id, question, created_at, expires_at
		FROM post_polls
		WHERE post_id = $1
	`
	
	var poll models.PostPoll
	err := r.db.GetContext(ctx, &poll, pollQuery, postID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil // No poll for this post
		}
		return nil, fmt.Errorf("failed to get post poll: %w", err)
	}
	
	// Get poll options
	optionsQuery := `
		SELECT id, poll_id, text, vote_count
		FROM poll_options
		WHERE poll_id = $1
		ORDER BY id
	`
	
	var options []models.PollOption
	err = r.db.SelectContext(ctx, &options, optionsQuery, poll.ID)
	if err != nil {
		return nil, fmt.Errorf("failed to get poll options: %w", err)
	}
	
	return &models.PostPollFull{
		PostPoll: poll,
		Options:  options,
	}, nil
}

// AddTagToPost adds a tag to a post
func (r *PostgresPostRepository) AddTagToPost(ctx context.Context, postID, tagID uuid.UUID) error {
	query := `
		INSERT INTO post_tags (post_id, tag_id)
		VALUES ($1, $2)
		ON CONFLICT (post_id, tag_id) DO NOTHING
	`
	
	_, err := r.db.ExecContext(ctx, query, postID, tagID)
	if err != nil {
		return fmt.Errorf("failed to add tag to post: %w", err)
	}
	
	return nil
}

// RemoveTagFromPost removes a tag from a post
func (r *PostgresPostRepository) RemoveTagFromPost(ctx context.Context, postID, tagID uuid.UUID) error {
	query := `DELETE FROM post_tags WHERE post_id = $1 AND tag_id = $2`
	
	result, err := r.db.ExecContext(ctx, query, postID, tagID)
	if err != nil {
		return fmt.Errorf("failed to remove tag from post: %w", err)
	}
	
	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}
	
	if rowsAffected == 0 {
		return fmt.Errorf("post tag not found")
	}
	
	return nil
}

// GetPostTags retrieves all tags for a post
func (r *PostgresPostRepository) GetPostTags(ctx context.Context, postID uuid.UUID) ([]*models.Tag, error) {
	query := `
		SELECT t.id, t.name, t.description, t.created_at
		FROM tags t
		JOIN post_tags pt ON t.id = pt.tag_id
		WHERE pt.post_id = $1
		ORDER BY t.name
	`
	
	var tags []*models.Tag
	err := r.db.SelectContext(ctx, &tags, query, postID)
	if err != nil {
		return nil, fmt.Errorf("failed to get post tags: %w", err)
	}
	
	return tags, nil
}

// VotePost adds or updates a vote on a post
func (r *PostgresPostRepository) VotePost(ctx context.Context, vote *models.Vote) error {
	tx, err := r.db.BeginTxx(ctx, nil)
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %w", err)
	}
	
	// Rollback transaction on error
	defer func() {
		if err != nil {
			_ = tx.Rollback()
		}
	}()
	
	// Check if user already voted
	existingVoteQuery := `
		SELECT id, is_upvote
		FROM votes
		WHERE post_id = $1 AND user_id = $2
	`
	
	var existingVote models.Vote
	err = tx.GetContext(ctx, &existingVote, existingVoteQuery, vote.PostID, vote.UserID)
	
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return fmt.Errorf("failed to check existing vote: %w", err)
	}
	
	if errors.Is(err, sql.ErrNoRows) {
		// No existing vote, insert new vote
		if vote.ID == uuid.Nil {
			vote.ID = uuid.New()
		}
		
		insertQuery := `
			INSERT INTO votes (id, post_id, user_id, is_upvote, created_at)
			VALUES (:id, :post_id, :user_id, :is_upvote, :created_at)
		`
		
		_, err = tx.NamedExecContext(ctx, insertQuery, vote)
		if err != nil {
			return fmt.Errorf("failed to insert vote: %w", err)
		}
		
		// Update post vote count
		updateCountQuery := `
			UPDATE posts
			SET up_votes = up_votes + $1, down_votes = down_votes + $2
			WHERE id = $3
		`
		
		upVoteIncrement := 0
		downVoteIncrement := 0
		
		if vote.IsUpvote {
			upVoteIncrement = 1
		} else {
			downVoteIncrement = 1
		}
		
		_, err = tx.ExecContext(ctx, updateCountQuery, upVoteIncrement, downVoteIncrement, vote.PostID)
		if err != nil {
			return fmt.Errorf("failed to update post vote count: %w", err)
		}
	} else {
		// Existing vote, update if changed
		if existingVote.IsUpvote != vote.IsUpvote {
			updateQuery := `
				UPDATE votes
				SET is_upvote = $1
				WHERE id = $2
			`
			
			_, err = tx.ExecContext(ctx, updateQuery, vote.IsUpvote, existingVote.ID)
			if err != nil {
				return fmt.Errorf("failed to update vote: %w", err)
			}
			
			// Update post vote count
			updateCountQuery := `
				UPDATE posts
				SET up_votes = up_votes + $1, down_votes = down_votes + $2
				WHERE id = $3
			`
			
			upVoteIncrement := 0
			downVoteIncrement := 0
			
			if vote.IsUpvote {
				upVoteIncrement = 1
				downVoteIncrement = -1
			} else {
				upVoteIncrement = -1
				downVoteIncrement = 1
			}
			
			_, err = tx.ExecContext(ctx, updateCountQuery, upVoteIncrement, downVoteIncrement, vote.PostID)
			if err != nil {
				return fmt.Errorf("failed to update post vote count: %w", err)
			}
		}
		
		// Set the ID to the existing vote ID
		vote.ID = existingVote.ID
	}
	
	// Commit transaction
	if err = tx.Commit(); err != nil {
		return fmt.Errorf("failed to commit transaction: %w", err)
	}
	
	return nil
}

// GetUserVote retrieves a user's vote on a post
func (r *PostgresPostRepository) GetUserVote(ctx context.Context, postID, userID uuid.UUID) (*models.Vote, error) {
	query := `
		SELECT id, post_id, user_id, is_upvote, created_at
		FROM votes
		WHERE post_id = $1 AND user_id = $2
	`
	
	var vote models.Vote
	err := r.db.GetContext(ctx, &vote, query, postID, userID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil // No vote found
		}
		return nil, fmt.Errorf("failed to get user vote: %w", err)
	}
	
	return &vote, nil
}

// VotePoll adds a vote to a poll option
func (r *PostgresPostRepository) VotePoll(ctx context.Context, vote *models.PollVote) error {
	tx, err := r.db.BeginTxx(ctx, nil)
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %w", err)
	}
	
	// Rollback transaction on error
	defer func() {
		if err != nil {
			_ = tx.Rollback()
		}
	}()
	
	// Check if user already voted on this poll
	existingVoteQuery := `
		SELECT id, poll_option_id
		FROM poll_votes
		WHERE poll_id = $1 AND user_id = $2
	`
	
	var existingVote models.PollVote
	err = tx.GetContext(ctx, &existingVote, existingVoteQuery, vote.PollID, vote.UserID)
	
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return fmt.Errorf("failed to check existing poll vote: %w", err)
	}
	
	if errors.Is(err, sql.ErrNoRows) {
		// No existing vote, insert new vote
		if vote.ID == uuid.Nil {
			vote.ID = uuid.New()
		}
		
		insertQuery := `
			INSERT INTO poll_votes (id, poll_id, poll_option_id, user_id, created_at)
			VALUES (:id, :poll_id, :poll_option_id, :user_id, :created_at)
		`
		
		_, err = tx.NamedExecContext(ctx, insertQuery, vote)
		if err != nil {
			return fmt.Errorf("failed to insert poll vote: %w", err)
		}
		
		// Increment option vote count
		updateCountQuery := `
			UPDATE poll_options
			SET vote_count = vote_count + 1
			WHERE id = $1
		`
		
		_, err = tx.ExecContext(ctx, updateCountQuery, vote.PollOptionID)
		if err != nil {
			return fmt.Errorf("failed to update poll option vote count: %w", err)
		}
	} else if existingVote.PollOptionID != vote.PollOptionID {
		// User is changing their vote to a different option
		
		// Decrement old option vote count
		decrementQuery := `
			UPDATE poll_options
			SET vote_count = vote_count - 1
			WHERE id = $1
		`
		
		_, err = tx.ExecContext(ctx, decrementQuery, existingVote.PollOptionID)
		if err != nil {
			return fmt.Errorf("failed to decrement old poll option vote count: %w", err)
		}
		
		// Increment new option vote count
		incrementQuery := `
			UPDATE poll_options
			SET vote_count = vote_count + 1
			WHERE id = $1
		`
		
		_, err = tx.ExecContext(ctx, incrementQuery, vote.PollOptionID)
		if err != nil {
			return fmt.Errorf("failed to increment new poll option vote count: %w", err)
		}
		
		// Update user's vote
		updateVoteQuery := `
			UPDATE poll_votes
			SET poll_option_id = $1
			WHERE id = $2
		`
		
		_, err = tx.ExecContext(ctx, updateVoteQuery, vote.PollOptionID, existingVote.ID)
		if err != nil {
			return fmt.Errorf("failed to update poll vote: %w", err)
		}
		
		// Set the ID to the existing vote ID
		vote.ID = existingVote.ID
	}
	
	// Commit transaction
	if err = tx.Commit(); err != nil {
		return fmt.Errorf("failed to commit transaction: %w", err)
	}
	
	return nil
}

// GetUserPollVote retrieves a user's vote on a poll
func (r *PostgresPostRepository) GetUserPollVote(ctx context.Context, pollID, userID uuid.UUID) (*models.PollVote, error) {
	query := `
		SELECT id, poll_id, poll_option_id, user_id, created_at
		FROM poll_votes
		WHERE poll_id = $1 AND user_id = $2
	`
	
	var vote models.PollVote
	err := r.db.GetContext(ctx, &vote, query, pollID, userID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil // No vote found
		}
		return nil, fmt.Errorf("failed to get user poll vote: %w", err)
	}
	
	return &vote, nil
}
