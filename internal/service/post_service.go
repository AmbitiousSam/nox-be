package service

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/noxtag/post-service/internal/models"
	"github.com/noxtag/post-service/internal/repository"
)

// PostService defines the interface for post business logic
type PostService interface {
	CreatePost(ctx context.Context, userID uuid.UUID, req *models.CreatePostRequest) (*models.PostResponse, error)
	GetPostByID(ctx context.Context, id uuid.UUID, userID *uuid.UUID) (*models.PostResponse, error)
	ListPosts(ctx context.Context, limit, offset int, tagNames []string, userID *uuid.UUID) ([]*models.PostResponse, error)
	UpdatePost(ctx context.Context, id, userID uuid.UUID, req *models.CreatePostRequest) (*models.PostResponse, error)
	DeletePost(ctx context.Context, id, userID uuid.UUID) error
	VotePost(ctx context.Context, id, userID uuid.UUID, req *models.VoteRequest) error
	VotePoll(ctx context.Context, pollID, userID uuid.UUID, req *models.PollVoteRequest) error
}

// DefaultPostService implements PostService interface
type DefaultPostService struct {
	postRepo repository.PostRepository
	tagRepo  repository.TagRepository
}

// NewPostService creates a new post service
func NewPostService(postRepo repository.PostRepository, tagRepo repository.TagRepository) PostService {
	return &DefaultPostService{
		postRepo: postRepo,
		tagRepo:  tagRepo,
	}
}

// CreatePost creates a new post
func (s *DefaultPostService) CreatePost(ctx context.Context, userID uuid.UUID, req *models.CreatePostRequest) (*models.PostResponse, error) {
	now := time.Now()
	
	// Create post
	post := &models.Post{
		ID:          uuid.New(),
		UserID:      userID,
		Title:       req.Title,
		ContentType: req.ContentType,
		TextContent: sql.NullString{},
		CreatedAt:   now,
		UpdatedAt:   now,
	}
	
	// Set text content if provided
	if req.TextContent != "" {
		post.TextContent = sql.NullString{
			String: req.TextContent,
			Valid:  true,
		}
	}
	
	if err := s.postRepo.CreatePost(ctx, post); err != nil {
		return nil, fmt.Errorf("failed to create post: %w", err)
	}
	
	// Add images if provided
	if req.ContentType == models.ContentTypeImage && len(req.Images) > 0 {
		for _, img := range req.Images {
			image := &models.PostImage{
				ID:        uuid.New(),
				PostID:    post.ID,
				ImageURL:  img.ImageURL,
				Caption:   img.Caption,
				CreatedAt: now,
			}
			
			if err := s.postRepo.AddPostImage(ctx, image); err != nil {
				return nil, fmt.Errorf("failed to add image to post: %w", err)
			}
		}
	}
	
	// Add poll if provided
	if req.ContentType == models.ContentTypePoll && req.Poll != nil {
		expiresAt := time.Time{}
		if req.Poll.ExpiresAt != "" {
			var err error
			expiresAt, err = time.Parse(time.RFC3339, req.Poll.ExpiresAt)
			if err != nil {
				return nil, fmt.Errorf("invalid expires_at format: %w", err)
			}
		}
		
		poll := &models.PostPoll{
			ID:        uuid.New(),
			PostID:    post.ID,
			Question:  req.Poll.Question,
			CreatedAt: now,
			ExpiresAt: expiresAt,
		}
		
		if err := s.postRepo.AddPostPoll(ctx, poll, req.Poll.Options); err != nil {
			return nil, fmt.Errorf("failed to add poll to post: %w", err)
		}
	}
	
	// Add tags if provided
	if len(req.Tags) > 0 {
		for _, tagName := range req.Tags {
			// Check if tag exists
			tag, err := s.tagRepo.GetTagByName(ctx, tagName, userID)
			if err != nil {
				// Create new tag if not exists
				tag = &models.Tag{
					ID:          uuid.New(),
					Name:        tagName,
					Description: "",
					CreatedAt:   now,
				}
				
				if err := s.tagRepo.CreateTag(ctx, tag); err != nil {
					return nil, fmt.Errorf("failed to create tag: %w", err)
				}
			}
			
			// Add tag to post
			if err := s.postRepo.AddTagToPost(ctx, post.ID, tag.ID); err != nil {
				return nil, fmt.Errorf("failed to add tag to post: %w", err)
			}
		}
	}
	
	// Get the complete post with all related data
	return s.GetPostByID(ctx, post.ID, &userID)
}

// GetPostByID retrieves a post by ID
func (s *DefaultPostService) GetPostByID(ctx context.Context, id uuid.UUID, userID *uuid.UUID) (*models.PostResponse, error) {
	// Get post
	post, err := s.postRepo.GetPostByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("failed to get post: %w", err)
	}
	
	// Get post images
	var images []*models.PostImage
	if post.ContentType == models.ContentTypeImage {
		images, err = s.postRepo.GetPostImages(ctx, post.ID)
		if err != nil {
			return nil, fmt.Errorf("failed to get post images: %w", err)
		}
	}
	
	// Get post poll
	var poll *models.PostPollFull
	if post.ContentType == models.ContentTypePoll {
		poll, err = s.postRepo.GetPostPoll(ctx, post.ID)
		if err != nil {
			return nil, fmt.Errorf("failed to get post poll: %w", err)
		}
	}
	
	// Get post tags
	tags, err := s.postRepo.GetPostTags(ctx, post.ID)
	if err != nil {
		return nil, fmt.Errorf("failed to get post tags: %w", err)
	}
	
	// Get user vote if userID provided
	var userVote *models.Vote
	if userID != nil {
		userVote, err = s.postRepo.GetUserVote(ctx, post.ID, *userID)
		if err != nil {
			return nil, fmt.Errorf("failed to get user vote: %w", err)
		}
	}
	
	// Convert to response
	response := &models.PostResponse{
		ID:          post.ID,
		UserID:      post.UserID,
		Title:       post.Title,
		ContentType: post.ContentType,
		CreatedAt:   post.CreatedAt,
		UpdatedAt:   post.UpdatedAt,
		UpVotes:     post.UpVotes,
		DownVotes:   post.DownVotes,
		UserVote:    userVote,
	}
	
	// Add text content if valid
	if post.TextContent.Valid {
		response.TextContent = post.TextContent.String
	}
	
	// Add images if any
	if len(images) > 0 {
		response.Images = make([]models.PostImage, len(images))
		for i, img := range images {
			response.Images[i] = *img
		}
	}
	
	// Add poll if any
	if poll != nil {
		response.Poll = poll
	}
	
	// Add tags if any
	if len(tags) > 0 {
		response.Tags = make([]models.Tag, len(tags))
		for i, tag := range tags {
			response.Tags[i] = *tag
		}
	}
	
	return response, nil
}

// ListPosts retrieves a list of posts with pagination and optional tag filtering
func (s *DefaultPostService) ListPosts(ctx context.Context, limit, offset int, tagNames []string, userID *uuid.UUID) ([]*models.PostResponse, error) {
	var tagIDs []uuid.UUID
	
	// Convert tag names to tag IDs if provided
	if len(tagNames) > 0 {
		for _, name := range tagNames {
			tag, err := s.tagRepo.GetTagByName(ctx, name, uuid.Nil)
			if err == nil {
				tagIDs = append(tagIDs, tag.ID)
			}
			// Ignore tags that don't exist
		}
	}
	
	// Get posts
	posts, err := s.postRepo.ListPosts(ctx, limit, offset, tagIDs)
	if err != nil {
		return nil, fmt.Errorf("failed to list posts: %w", err)
	}
	
	// Convert to response
	responses := make([]*models.PostResponse, 0, len(posts))
	for _, post := range posts {
		response, err := s.GetPostByID(ctx, post.ID, userID)
		if err != nil {
			return nil, fmt.Errorf("failed to get post details: %w", err)
		}
		
		responses = append(responses, response)
	}
	
	return responses, nil
}

// UpdatePost updates an existing post
func (s *DefaultPostService) UpdatePost(ctx context.Context, id, userID uuid.UUID, req *models.CreatePostRequest) (*models.PostResponse, error) {
	// Get post
	post, err := s.postRepo.GetPostByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("failed to get post: %w", err)
	}
	
	// Check if user is the owner
	if post.UserID != userID {
		return nil, fmt.Errorf("unauthorized: user is not the post owner")
	}
	
	// Update post fields
	post.Title = req.Title
	if req.TextContent != "" {
		post.TextContent = sql.NullString{
			String: req.TextContent,
			Valid:  true,
		}
	}
	
	// Update post in database
	if err := s.postRepo.UpdatePost(ctx, post); err != nil {
		return nil, fmt.Errorf("failed to update post: %w", err)
	}
	
	// Get updated post
	return s.GetPostByID(ctx, post.ID, &userID)
}

// DeletePost deletes a post
func (s *DefaultPostService) DeletePost(ctx context.Context, id, userID uuid.UUID) error {
	// Get post
	post, err := s.postRepo.GetPostByID(ctx, id)
	if err != nil {
		return fmt.Errorf("failed to get post: %w", err)
	}
	
	// Check if user is the owner
	if post.UserID != userID {
		return fmt.Errorf("unauthorized: user is not the post owner")
	}
	
	// Delete post
	if err := s.postRepo.DeletePost(ctx, id); err != nil {
		return fmt.Errorf("failed to delete post: %w", err)
	}
	
	return nil
}

// VotePost adds or updates a vote on a post
func (s *DefaultPostService) VotePost(ctx context.Context, id, userID uuid.UUID, req *models.VoteRequest) error {
	// Check if post exists
	_, err := s.postRepo.GetPostByID(ctx, id)
	if err != nil {
		return fmt.Errorf("failed to get post: %w", err)
	}
	
	// Create vote
	vote := &models.Vote{
		ID:        uuid.New(),
		PostID:    id,
		UserID:    userID,
		IsUpvote:  req.IsUpvote,
		CreatedAt: time.Now(),
	}
	
	// Add or update vote
	if err := s.postRepo.VotePost(ctx, vote); err != nil {
		return fmt.Errorf("failed to vote on post: %w", err)
	}
	
	return nil
}

// VotePoll adds a vote to a poll option
func (s *DefaultPostService) VotePoll(ctx context.Context, pollID, userID uuid.UUID, req *models.PollVoteRequest) error {
	// Create vote
	vote := &models.PollVote{
		ID:           uuid.New(),
		PollID:       pollID,
		PollOptionID: req.OptionID,
		UserID:       userID,
		CreatedAt:    time.Now(),
	}
	
	// Add or update vote
	if err := s.postRepo.VotePoll(ctx, vote); err != nil {
		return fmt.Errorf("failed to vote on poll: %w", err)
	}
	
	return nil
}
