package api

import (
	"errors"
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/noxtag/post-service/internal/models"
	"github.com/noxtag/post-service/internal/service"
)

// TagHandler handles HTTP requests for tags
type TagHandler struct {
	tagService service.TagService
}

// GetUserIDFromContext extracts the user ID from the Gin context
// This assumes that the auth middleware has already set the user ID in the context
func GetUserIDFromContext(c *gin.Context) (uuid.UUID, error) {
	userID, exists := c.Get("userID")
	if !exists {
		return uuid.Nil, errors.New("user ID not found in context")
	}
	
	id, ok := userID.(uuid.UUID)
	if !ok {
		return uuid.Nil, errors.New("user ID is not a valid UUID")
	}
	
	return id, nil
}

// NewTagHandler creates a new tag handler
func NewTagHandler(tagService service.TagService) *TagHandler {
	return &TagHandler{
		tagService: tagService,
	}
}

// RegisterRoutes registers the routes for the tag handler
func (h *TagHandler) RegisterRoutes(router *gin.RouterGroup, authMiddleware gin.HandlerFunc) {
	tags := router.Group("/tags")
	{
		// Public routes
		tags.GET("", h.ListPublicTags)
		tags.GET("/all", h.ListTags)
		tags.GET("/:id", h.GetTag)
		
		// Protected routes
		authenticated := tags.Group("/")
		authenticated.Use(authMiddleware)
		{
			authenticated.GET("/my", h.ListUserTags)
			authenticated.POST("", h.CreateTag)
			authenticated.POST("/user", h.CreateUserTag)
			authenticated.PUT("/:id", h.UpdateTag)
			authenticated.PUT("/user/:id", h.UpdateUserTag)
			authenticated.DELETE("/:id", h.DeleteTag)
		}
	}
}

// CreateTag handles the creation of a new system tag (admin only)
// @Summary Create a new system tag
// @Description Create a new system tag (admin only)
// @Tags tags
// @Accept json
// @Produce json
// @Param tag body struct{Name string `json:"name"` Description string `json:"description"`} true "Tag data"
// @Success 201 {object} models.Tag
// @Failure 400 {object} ErrorResponse
// @Failure 401 {object} ErrorResponse
// @Failure 403 {object} ErrorResponse
// @Failure 409 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /api/v1/tags [post]
// @Security BearerAuth
func (h *TagHandler) CreateTag(c *gin.Context) {
	// Parse request body
	var req struct {
		Name        string `json:"name" binding:"required"`
		Description string `json:"description"`
	}
	
	if err := c.ShouldBindJSON(&req); err != nil {
		RespondWithError(c, http.StatusBadRequest, "Invalid request: "+err.Error())
		return
	}
	
	// TODO: Check for admin permission
	// This should involve a more comprehensive authentication system
	// For now, we'll allow any authenticated user to create a system tag
	
	// Create tag
	tag, err := h.tagService.CreateTag(c, req.Name, req.Description)
	if err != nil {
		if strings.Contains(err.Error(), "already exists") {
			RespondWithError(c, http.StatusConflict, err.Error())
			return
		}
		RespondWithError(c, http.StatusInternalServerError, "Failed to create tag: "+err.Error())
		return
	}
	
	c.JSON(http.StatusCreated, tag)
}

// CreateUserTag handles the creation of a new user-specific tag
// @Summary Create a new user tag
// @Description Create a new tag associated with the authenticated user
// @Tags tags
// @Accept json
// @Produce json
// @Param tag body struct{Name string `json:"name"` Description string `json:"description"` Visibility string `json:"visibility"`} true "Tag data"
// @Success 201 {object} models.Tag
// @Failure 400 {object} ErrorResponse
// @Failure 401 {object} ErrorResponse
// @Failure 409 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /api/v1/tags/user [post]
// @Security BearerAuth
func (h *TagHandler) CreateUserTag(c *gin.Context) {
	// Parse request body
	var req struct {
		Name        string `json:"name" binding:"required"`
		Description string `json:"description"`
		Visibility  string `json:"visibility"`
	}
	
	if err := c.ShouldBindJSON(&req); err != nil {
		RespondWithError(c, http.StatusBadRequest, "Invalid request: "+err.Error())
		return
	}
	
	// Get user from context
	userID, err := GetUserIDFromContext(c)
	if err != nil {
		RespondWithError(c, http.StatusUnauthorized, "Unauthorized: "+err.Error())
		return
	}
	
	// Validate visibility
	visibility := models.TagVisibilityPublic
	if req.Visibility == string(models.TagVisibilityPrivate) {
		visibility = models.TagVisibilityPrivate
	}
	
	// Create user tag
	tag, err := h.tagService.CreateUserTag(c, req.Name, req.Description, userID, visibility)
	if err != nil {
		if strings.Contains(err.Error(), "already have a tag") {
			RespondWithError(c, http.StatusConflict, err.Error())
			return
		}
		RespondWithError(c, http.StatusInternalServerError, "Failed to create tag: "+err.Error())
		return
	}
	
	c.JSON(http.StatusCreated, tag)
}

// GetTag handles the retrieval of a tag by ID
// @Summary Get a tag by ID
// @Description Get a tag by its ID
// @Tags tags
// @Produce json
// @Param id path string true "Tag ID"
// @Success 200 {object} models.Tag
// @Failure 400 {object} ErrorResponse
// @Failure 404 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /api/v1/tags/{id} [get]
func (h *TagHandler) GetTag(c *gin.Context) {
	// Parse tag ID
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		RespondWithError(c, http.StatusBadRequest, "Invalid tag ID")
		return
	}
	
	// Get tag
	tag, err := h.tagService.GetTagByID(c, id)
	if err != nil {
		if strings.Contains(err.Error(), "not found") {
			RespondWithError(c, http.StatusNotFound, "Tag not found")
			return
		}
		RespondWithError(c, http.StatusInternalServerError, "Failed to get tag: "+err.Error())
		return
	}
	
	c.JSON(http.StatusOK, tag)
}

// ListTags handles the retrieval of all tags with pagination
// @Summary List all tags
// @Description List all tags with pagination (including both system and user tags)
// @Tags tags
// @Produce json
// @Param limit query int false "Limit" default(50)
// @Param offset query int false "Offset" default(0)
// @Success 200 {array} models.Tag
// @Failure 500 {object} ErrorResponse
// @Router /api/v1/tags/all [get]
func (h *TagHandler) ListTags(c *gin.Context) {
	// Parse pagination parameters
	limitStr := c.DefaultQuery("limit", "50")
	offsetStr := c.DefaultQuery("offset", "0")
	
	limit, err := strconv.Atoi(limitStr)
	if err != nil || limit < 1 {
		limit = 50
	}
	
	offset, err := strconv.Atoi(offsetStr)
	if err != nil || offset < 0 {
		offset = 0
	}
	
	// List all tags
	tags, err := h.tagService.ListTags(c, limit, offset)
	if err != nil {
		RespondWithError(c, http.StatusInternalServerError, "Failed to list tags: "+err.Error())
		return
	}
	
	c.JSON(http.StatusOK, tags)
}

// ListPublicTags handles the retrieval of public tags with pagination
// @Summary List public tags
// @Description List public tags with pagination
// @Tags tags
// @Produce json
// @Param limit query int false "Limit" default(50)
// @Param offset query int false "Offset" default(0)
// @Success 200 {array} models.Tag
// @Failure 500 {object} ErrorResponse
// @Router /api/v1/tags [get]
func (h *TagHandler) ListPublicTags(c *gin.Context) {
	// Parse pagination parameters
	limitStr := c.DefaultQuery("limit", "50")
	offsetStr := c.DefaultQuery("offset", "0")
	
	limit, err := strconv.Atoi(limitStr)
	if err != nil || limit < 1 {
		limit = 50
	}
	
	offset, err := strconv.Atoi(offsetStr)
	if err != nil || offset < 0 {
		offset = 0
	}
	
	// List public tags
	tags, err := h.tagService.ListPublicTags(c, limit, offset)
	if err != nil {
		RespondWithError(c, http.StatusInternalServerError, "Failed to list public tags: "+err.Error())
		return
	}
	
	c.JSON(http.StatusOK, tags)
}

// ListUserTags handles the retrieval of tags created by the authenticated user
// @Summary List user's tags
// @Description List tags created by the authenticated user
// @Tags tags
// @Produce json
// @Param limit query int false "Limit" default(50)
// @Param offset query int false "Offset" default(0)
// @Success 200 {array} models.Tag
// @Failure 401 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /api/v1/tags/my [get]
// @Security BearerAuth
func (h *TagHandler) ListUserTags(c *gin.Context) {
	// Get user from context
	userID, err := GetUserIDFromContext(c)
	if err != nil {
		RespondWithError(c, http.StatusUnauthorized, "Unauthorized: "+err.Error())
		return
	}
	
	// Parse pagination parameters
	limitStr := c.DefaultQuery("limit", "50")
	offsetStr := c.DefaultQuery("offset", "0")
	
	limit, err := strconv.Atoi(limitStr)
	if err != nil || limit < 1 {
		limit = 50
	}
	
	offset, err := strconv.Atoi(offsetStr)
	if err != nil || offset < 0 {
		offset = 0
	}
	
	// List user tags
	tags, err := h.tagService.ListUserTags(c, userID, limit, offset)
	if err != nil {
		RespondWithError(c, http.StatusInternalServerError, "Failed to list user tags: "+err.Error())
		return
	}
	
	c.JSON(http.StatusOK, tags)
}

// UpdateTag handles the update of a system tag (admin only)
// @Summary Update a system tag
// @Description Update a system tag by its ID (admin only)
// @Tags tags
// @Accept json
// @Produce json
// @Param id path string true "Tag ID"
// @Param tag body struct{Name string `json:"name"` Description string `json:"description"`} true "Updated tag data"
// @Success 200 {object} models.Tag
// @Failure 400 {object} ErrorResponse
// @Failure 401 {object} ErrorResponse
// @Failure 403 {object} ErrorResponse
// @Failure 404 {object} ErrorResponse
// @Failure 409 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /api/v1/tags/{id} [put]
// @Security BearerAuth
func (h *TagHandler) UpdateTag(c *gin.Context) {
	// Parse tag ID
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		RespondWithError(c, http.StatusBadRequest, "Invalid tag ID")
		return
	}
	
	// TODO: Check for admin permission
	// This should involve a more comprehensive authentication system
	// For now, we'll allow any authenticated user to update a system tag
	
	// Parse request body
	var req struct {
		Name        string `json:"name" binding:"required"`
		Description string `json:"description"`
	}
	
	if err := c.ShouldBindJSON(&req); err != nil {
		RespondWithError(c, http.StatusBadRequest, "Invalid request: "+err.Error())
		return
	}
	
	// Update tag
	tag, err := h.tagService.UpdateTag(c, id, req.Name, req.Description)
	if err != nil {
		if strings.Contains(err.Error(), "not found") {
			RespondWithError(c, http.StatusNotFound, "Tag not found")
			return
		}
		if strings.Contains(err.Error(), "already exists") {
			RespondWithError(c, http.StatusConflict, err.Error())
			return
		}
		RespondWithError(c, http.StatusInternalServerError, "Failed to update tag: "+err.Error())
		return
	}
	
	c.JSON(http.StatusOK, tag)
}

// UpdateUserTag handles the update of a user-created tag
// @Summary Update a user tag
// @Description Update a user-created tag by its ID
// @Tags tags
// @Accept json
// @Produce json
// @Param id path string true "Tag ID"
// @Param tag body struct{Name string `json:"name"` Description string `json:"description"` Visibility string `json:"visibility"`} true "Updated tag data"
// @Success 200 {object} models.Tag
// @Failure 400 {object} ErrorResponse
// @Failure 401 {object} ErrorResponse
// @Failure 403 {object} ErrorResponse
// @Failure 404 {object} ErrorResponse
// @Failure 409 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /api/v1/tags/user/{id} [put]
// @Security BearerAuth
func (h *TagHandler) UpdateUserTag(c *gin.Context) {
	// Parse tag ID
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		RespondWithError(c, http.StatusBadRequest, "Invalid tag ID")
		return
	}
	
	// Get user from context
	userID, err := GetUserIDFromContext(c)
	if err != nil {
		RespondWithError(c, http.StatusUnauthorized, "Unauthorized: "+err.Error())
		return
	}
	
	// Check if tag belongs to user (can only update own tags)
	tag, err := h.tagService.GetTagByID(c, id)
	if err != nil {
		if strings.Contains(err.Error(), "not found") {
			RespondWithError(c, http.StatusNotFound, "Tag not found")
			return
		}
		RespondWithError(c, http.StatusInternalServerError, "Failed to get tag: "+err.Error())
		return
	}
	
	if tag.CreatorID != userID {
		RespondWithError(c, http.StatusForbidden, "You can only update your own tags")
		return
	}
	
	// Parse request body
	var req struct {
		Name        string `json:"name" binding:"required"`
		Description string `json:"description"`
		Visibility  string `json:"visibility"`
	}
	
	if err := c.ShouldBindJSON(&req); err != nil {
		RespondWithError(c, http.StatusBadRequest, "Invalid request: "+err.Error())
		return
	}
	
	// Validate visibility
	visibility := models.TagVisibilityPublic
	if req.Visibility == string(models.TagVisibilityPrivate) {
		visibility = models.TagVisibilityPrivate
	}
	
	// Update tag
	updatedTag, err := h.tagService.UpdateUserTag(c, id, req.Name, req.Description, visibility)
	if err != nil {
		if strings.Contains(err.Error(), "not found") {
			RespondWithError(c, http.StatusNotFound, "Tag not found")
			return
		}
		if strings.Contains(err.Error(), "already exists") {
			RespondWithError(c, http.StatusConflict, err.Error())
			return
		}
		RespondWithError(c, http.StatusInternalServerError, "Failed to update tag: "+err.Error())
		return
	}
	
	c.JSON(http.StatusOK, updatedTag)
}

// DeleteTag handles the deletion of a tag
// @Summary Delete a tag
// @Description Delete a tag by its ID
// @Tags tags
// @Param id path string true "Tag ID"
// @Success 204 "No Content"
// @Failure 400 {object} ErrorResponse
// @Failure 401 {object} ErrorResponse
// @Failure 403 {object} ErrorResponse
// @Failure 404 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /api/v1/tags/{id} [delete]
// @Security BearerAuth
func (h *TagHandler) DeleteTag(c *gin.Context) {
	// Parse tag ID
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		RespondWithError(c, http.StatusBadRequest, "Invalid tag ID")
		return
	}
	
	// Get user from context
	userID, err := GetUserIDFromContext(c)
	if err != nil {
		RespondWithError(c, http.StatusUnauthorized, "Unauthorized: "+err.Error())
		return
	}
	
	// Check if tag exists and belongs to user (can only delete own tags unless admin)
	tag, err := h.tagService.GetTagByID(c, id)
	if err != nil {
		if strings.Contains(err.Error(), "not found") {
			RespondWithError(c, http.StatusNotFound, "Tag not found")
			return
		}
		RespondWithError(c, http.StatusInternalServerError, "Failed to get tag: "+err.Error())
		return
	}
	
	// Check if user is deleting their own tag or if it's a system tag (admin only)
	if tag.CreatorID != uuid.Nil && tag.CreatorID != userID {
		RespondWithError(c, http.StatusForbidden, "You can only delete your own tags")
		return
	}
	
	// TODO: Add admin check for system tags
	// This should involve a more comprehensive authentication system
	// For now, we'll allow any authenticated user to delete system tags
	
	// Delete tag
	err = h.tagService.DeleteTag(c, id)
	if err != nil {
		if strings.Contains(err.Error(), "not found") {
			RespondWithError(c, http.StatusNotFound, "Tag not found")
			return
		}
		RespondWithError(c, http.StatusInternalServerError, "Failed to delete tag: "+err.Error())
		return
	}
	
	c.Status(http.StatusNoContent)
}
