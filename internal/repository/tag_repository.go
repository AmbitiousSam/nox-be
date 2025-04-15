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

// TagRepository defines the interface for tag data access
type TagRepository interface {
	CreateTag(ctx context.Context, tag *models.Tag) error
	GetTagByID(ctx context.Context, id uuid.UUID) (*models.Tag, error)
	GetTagByName(ctx context.Context, name string, creatorID uuid.UUID) (*models.Tag, error)
	ListTags(ctx context.Context, limit, offset int) ([]*models.Tag, error)
	ListTagsByCreator(ctx context.Context, creatorID uuid.UUID, limit, offset int) ([]*models.Tag, error)
	ListPublicTags(ctx context.Context, limit, offset int) ([]*models.Tag, error)
	UpdateTag(ctx context.Context, tag *models.Tag) error
	DeleteTag(ctx context.Context, id uuid.UUID) error
}

// PostgresTagRepository implements TagRepository interface
type PostgresTagRepository struct {
	db *sqlx.DB
}

// NewTagRepository creates a new tag repository
func NewTagRepository(db *sqlx.DB) TagRepository {
	return &PostgresTagRepository{
		db: db,
	}
}

// CreateTag creates a new tag
func (r *PostgresTagRepository) CreateTag(ctx context.Context, tag *models.Tag) error {
	query := `
		INSERT INTO tags (id, name, description, creator_id, visibility, created_at)
		VALUES (:id, :name, :description, :creator_id, :visibility, :created_at)
	`
	
	if tag.ID == uuid.Nil {
		tag.ID = uuid.New()
	}
	
	// Set default visibility if not provided
	if tag.Visibility == "" {
		tag.Visibility = models.TagVisibilityPublic
	}
	
	_, err := r.db.NamedExecContext(ctx, query, tag)
	if err != nil {
		return fmt.Errorf("failed to create tag: %w", err)
	}
	
	return nil
}

// GetTagByID retrieves a tag by ID
func (r *PostgresTagRepository) GetTagByID(ctx context.Context, id uuid.UUID) (*models.Tag, error) {
	query := `
		SELECT id, name, description, creator_id, visibility, created_at
		FROM tags
		WHERE id = $1
	`
	
	var tag models.Tag
	err := r.db.GetContext(ctx, &tag, query, id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, fmt.Errorf("tag not found: %w", err)
		}
		return nil, fmt.Errorf("failed to get tag: %w", err)
	}
	
	return &tag, nil
}

// GetTagByName retrieves a tag by name and creator_id
func (r *PostgresTagRepository) GetTagByName(ctx context.Context, name string, creatorID uuid.UUID) (*models.Tag, error) {
	query := `
		SELECT id, name, description, creator_id, visibility, created_at
		FROM tags
		WHERE name = $1 AND (creator_id = $2 OR creator_id IS NULL)
		ORDER BY creator_id NULLS LAST
		LIMIT 1
	`
	
	var tag models.Tag
	err := r.db.GetContext(ctx, &tag, query, name, creatorID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, fmt.Errorf("tag not found: %w", err)
		}
		return nil, fmt.Errorf("failed to get tag: %w", err)
	}
	
	return &tag, nil
}

// ListTags retrieves a list of all tags with pagination
func (r *PostgresTagRepository) ListTags(ctx context.Context, limit, offset int) ([]*models.Tag, error) {
	query := `
		SELECT id, name, description, creator_id, visibility, created_at
		FROM tags
		ORDER BY name
		LIMIT $1 OFFSET $2
	`
	
	var tags []*models.Tag
	err := r.db.SelectContext(ctx, &tags, query, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("failed to list tags: %w", err)
	}
	
	return tags, nil
}

// ListTagsByCreator retrieves a list of tags created by a specific user
func (r *PostgresTagRepository) ListTagsByCreator(ctx context.Context, creatorID uuid.UUID, limit, offset int) ([]*models.Tag, error) {
	query := `
		SELECT id, name, description, creator_id, visibility, created_at
		FROM tags
		WHERE creator_id = $1
		ORDER BY name
		LIMIT $2 OFFSET $3
	`
	
	var tags []*models.Tag
	err := r.db.SelectContext(ctx, &tags, query, creatorID, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("failed to list tags by creator: %w", err)
	}
	
	return tags, nil
}

// ListPublicTags retrieves a list of public tags with pagination
func (r *PostgresTagRepository) ListPublicTags(ctx context.Context, limit, offset int) ([]*models.Tag, error) {
	query := `
		SELECT id, name, description, creator_id, visibility, created_at
		FROM tags
		WHERE visibility = 'public'
		ORDER BY name
		LIMIT $1 OFFSET $2
	`
	
	var tags []*models.Tag
	err := r.db.SelectContext(ctx, &tags, query, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("failed to list public tags: %w", err)
	}
	
	return tags, nil
}

// UpdateTag updates an existing tag
func (r *PostgresTagRepository) UpdateTag(ctx context.Context, tag *models.Tag) error {
	query := `
		UPDATE tags
		SET name = :name, description = :description, visibility = :visibility
		WHERE id = :id
	`
	
	result, err := r.db.NamedExecContext(ctx, query, tag)
	if err != nil {
		return fmt.Errorf("failed to update tag: %w", err)
	}
	
	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}
	
	if rowsAffected == 0 {
		return fmt.Errorf("tag not found")
	}
	
	return nil
}

// DeleteTag deletes a tag
func (r *PostgresTagRepository) DeleteTag(ctx context.Context, id uuid.UUID) error {
	query := `DELETE FROM tags WHERE id = $1`
	
	result, err := r.db.ExecContext(ctx, query, id)
	if err != nil {
		return fmt.Errorf("failed to delete tag: %w", err)
	}
	
	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}
	
	if rowsAffected == 0 {
		return fmt.Errorf("tag not found")
	}
	
	return nil
}
