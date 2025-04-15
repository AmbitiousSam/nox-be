package service

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/noxtag/post-service/internal/models"
	"github.com/noxtag/post-service/internal/repository"
)

// TagService defines the interface for tag business logic
type TagService interface {
	CreateTag(ctx context.Context, name, description string) (*models.Tag, error)
	CreateUserTag(ctx context.Context, name, description string, creatorID uuid.UUID, visibility models.TagVisibility) (*models.Tag, error)
	GetTagByID(ctx context.Context, id uuid.UUID) (*models.Tag, error)
	GetTagByName(ctx context.Context, name string, creatorID uuid.UUID) (*models.Tag, error)
	ListTags(ctx context.Context, limit, offset int) ([]*models.Tag, error)
	ListPublicTags(ctx context.Context, limit, offset int) ([]*models.Tag, error)
	ListUserTags(ctx context.Context, creatorID uuid.UUID, limit, offset int) ([]*models.Tag, error)
	UpdateTag(ctx context.Context, id uuid.UUID, name, description string) (*models.Tag, error)
	UpdateUserTag(ctx context.Context, id uuid.UUID, name, description string, visibility models.TagVisibility) (*models.Tag, error)
	DeleteTag(ctx context.Context, id uuid.UUID) error
}

// DefaultTagService implements TagService interface
type DefaultTagService struct {
	tagRepo repository.TagRepository
}

// NewTagService creates a new tag service
func NewTagService(tagRepo repository.TagRepository) TagService {
	return &DefaultTagService{
		tagRepo: tagRepo,
	}
}

// CreateTag creates a new system tag (not associated with a specific user)
func (s *DefaultTagService) CreateTag(ctx context.Context, name, description string) (*models.Tag, error) {
	// Check if tag with same name already exists
	existingTag, err := s.tagRepo.GetTagByName(ctx, name, uuid.Nil)
	if err == nil && existingTag != nil {
		return nil, fmt.Errorf("tag with name '%s' already exists", name)
	}
	
	// Create tag
	tag := &models.Tag{
		ID:          uuid.New(),
		Name:        name,
		Description: description,
		Visibility:  models.TagVisibilityPublic,
		CreatedAt:   time.Now(),
	}
	
	if err := s.tagRepo.CreateTag(ctx, tag); err != nil {
		return nil, fmt.Errorf("failed to create tag: %w", err)
	}
	
	return tag, nil
}

// CreateUserTag creates a new tag associated with a specific user
func (s *DefaultTagService) CreateUserTag(ctx context.Context, name, description string, creatorID uuid.UUID, visibility models.TagVisibility) (*models.Tag, error) {
	// Check if tag with same name already exists for this user
	existingTag, err := s.tagRepo.GetTagByName(ctx, name, creatorID)
	if err == nil && existingTag != nil && existingTag.CreatorID == creatorID {
		return nil, fmt.Errorf("you already have a tag with name '%s'", name)
	}
	
	// Create tag
	tag := &models.Tag{
		ID:          uuid.New(),
		Name:        name,
		Description: description,
		CreatorID:   creatorID,
		Visibility:  visibility,
		CreatedAt:   time.Now(),
	}
	
	if err := s.tagRepo.CreateTag(ctx, tag); err != nil {
		return nil, fmt.Errorf("failed to create tag: %w", err)
	}
	
	return tag, nil
}

// GetTagByID retrieves a tag by ID
func (s *DefaultTagService) GetTagByID(ctx context.Context, id uuid.UUID) (*models.Tag, error) {
	tag, err := s.tagRepo.GetTagByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("failed to get tag: %w", err)
	}
	
	return tag, nil
}

// GetTagByName retrieves a tag by name and creator ID
func (s *DefaultTagService) GetTagByName(ctx context.Context, name string, creatorID uuid.UUID) (*models.Tag, error) {
	tag, err := s.tagRepo.GetTagByName(ctx, name, creatorID)
	if err != nil {
		return nil, fmt.Errorf("failed to get tag: %w", err)
	}
	
	return tag, nil
}

// ListTags retrieves a list of all tags with pagination
func (s *DefaultTagService) ListTags(ctx context.Context, limit, offset int) ([]*models.Tag, error) {
	tags, err := s.tagRepo.ListTags(ctx, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("failed to list tags: %w", err)
	}
	
	return tags, nil
}

// ListPublicTags retrieves a list of public tags with pagination
func (s *DefaultTagService) ListPublicTags(ctx context.Context, limit, offset int) ([]*models.Tag, error) {
	tags, err := s.tagRepo.ListPublicTags(ctx, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("failed to list public tags: %w", err)
	}
	
	return tags, nil
}

// ListUserTags retrieves a list of tags created by a specific user
func (s *DefaultTagService) ListUserTags(ctx context.Context, creatorID uuid.UUID, limit, offset int) ([]*models.Tag, error) {
	tags, err := s.tagRepo.ListTagsByCreator(ctx, creatorID, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("failed to list user tags: %w", err)
	}
	
	return tags, nil
}

// UpdateTag updates an existing tag
func (s *DefaultTagService) UpdateTag(ctx context.Context, id uuid.UUID, name, description string) (*models.Tag, error) {
	// Check if tag exists
	tag, err := s.tagRepo.GetTagByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("failed to get tag: %w", err)
	}
	
	// Check if new name is already taken by another tag
	if tag.Name != name {
		existingTag, err := s.tagRepo.GetTagByName(ctx, name, uuid.Nil)
		if err == nil && existingTag != nil && existingTag.ID != id {
			return nil, fmt.Errorf("tag with name '%s' already exists", name)
		}
	}
	
	// Update tag fields
	tag.Name = name
	tag.Description = description
	
	// Update tag in database
	if err := s.tagRepo.UpdateTag(ctx, tag); err != nil {
		return nil, fmt.Errorf("failed to update tag: %w", err)
	}
	
	return tag, nil
}

// UpdateUserTag updates an existing user-created tag
func (s *DefaultTagService) UpdateUserTag(ctx context.Context, id uuid.UUID, name, description string, visibility models.TagVisibility) (*models.Tag, error) {
	// Check if tag exists
	tag, err := s.tagRepo.GetTagByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("failed to get tag: %w", err)
	}
	
	// Check if new name is already taken by another tag
	if tag.Name != name {
		existingTag, err := s.tagRepo.GetTagByName(ctx, name, tag.CreatorID)
		if err == nil && existingTag != nil && existingTag.ID != id {
			return nil, fmt.Errorf("tag with name '%s' already exists", name)
		}
	}
	
	// Update tag fields
	tag.Name = name
	tag.Description = description
	tag.Visibility = visibility
	
	// Update tag in database
	if err := s.tagRepo.UpdateTag(ctx, tag); err != nil {
		return nil, fmt.Errorf("failed to update tag: %w", err)
	}
	
	return tag, nil
}

// DeleteTag deletes a tag
func (s *DefaultTagService) DeleteTag(ctx context.Context, id uuid.UUID) error {
	// Check if tag exists
	_, err := s.tagRepo.GetTagByID(ctx, id)
	if err != nil {
		return fmt.Errorf("failed to get tag: %w", err)
	}
	
	// Delete tag
	if err := s.tagRepo.DeleteTag(ctx, id); err != nil {
		return fmt.Errorf("failed to delete tag: %w", err)
	}
	
	return nil
}
