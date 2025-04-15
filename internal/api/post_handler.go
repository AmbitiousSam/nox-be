package api

import (
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/noxtag/post-service/internal/models"
	"github.com/noxtag/post-service/internal/service"
)

// PostHandler handles HTTP requests for posts
type PostHandler struct {
	postService service.PostService
}

// NewPostHandler creates a new post handler
func NewPostHandler(postService service.PostService) *PostHandler {
	return &PostHandler{
		postService: postService,
	}
}

// RegisterRoutes registers the routes for the post handler
func (h *PostHandler) RegisterRoutes(router *gin.RouterGroup, authMiddleware, optionalAuthMiddleware gin.HandlerFunc) {
	posts := router.Group("/posts")
	{
		// Public routes with optional auth
		posts.GET("", optionalAuthMiddleware, h.ListPosts)
		posts.GET("/:id", optionalAuthMiddleware, h.GetPost)
		
		// Protected routes
		authenticated := posts.Group("/")
		authenticated.Use(authMiddleware)
		{
			authenticated.POST("", h.CreatePost)
			authenticated.PUT("/:id", h.UpdatePost)
			authenticated.DELETE("/:id", h.DeletePost)
			authenticated.POST("/:id/vote", h.VotePost)
			authenticated.POST("/polls/:id/vote", h.VotePoll)
		}
	}
}

// CreatePost handles the creation of a new post
// @Summary Create a new post
// @Description Create a new post with text, images, or poll
// @Tags posts
// @Accept json
// @Produce json
// @Param post body models.CreatePostRequest true "Post data"
// @Success 201 {object} models.PostResponse
// @Failure 400 {object} ErrorResponse
// @Failure 401 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /api/v1/posts [post]
// @Security BearerAuth
func (h *PostHandler) CreatePost(c *gin.Context) {
	// Get user from context
	user, exists := GetUserFromContext(c)
	if !exists {
		RespondWithError(c, http.StatusUnauthorized, "User not authenticated")
		return
	}
	
	// Parse request body
	var req models.CreatePostRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		RespondWithError(c, http.StatusBadRequest, "Invalid request: "+err.Error())
		return
	}
	
	// Validate content type
	if req.ContentType != models.ContentTypeText && 
	   req.ContentType != models.ContentTypeImage && 
	   req.ContentType != models.ContentTypePoll {
		RespondWithError(c, http.StatusBadRequest, "Invalid content type")
		return
	}
	
	// Additional validation based on content type
	if req.ContentType == models.ContentTypeImage && len(req.Images) == 0 {
		RespondWithError(c, http.StatusBadRequest, "Image content type requires at least one image")
		return
	}
	
	if req.ContentType == models.ContentTypePoll {
		if req.Poll == nil {
			RespondWithError(c, http.StatusBadRequest, "Poll content type requires poll data")
			return
		}
		if len(req.Poll.Options) < 2 {
			RespondWithError(c, http.StatusBadRequest, "Poll requires at least two options")
			return
		}
	}
	
	// Create post
	post, err := h.postService.CreatePost(c, user.ID, &req)
	if err != nil {
		RespondWithError(c, http.StatusInternalServerError, "Failed to create post: "+err.Error())
		return
	}
	
	c.JSON(http.StatusCreated, post)
}

// GetPost handles the retrieval of a post by ID
// @Summary Get a post by ID
// @Description Get a post by its ID
// @Tags posts
// @Produce json
// @Param id path string true "Post ID"
// @Success 200 {object} models.PostResponse
// @Failure 400 {object} ErrorResponse
// @Failure 404 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /api/v1/posts/{id} [get]
func (h *PostHandler) GetPost(c *gin.Context) {
	// Parse post ID
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		RespondWithError(c, http.StatusBadRequest, "Invalid post ID")
		return
	}
	
	// Get user from context (if authenticated)
	var userID *uuid.UUID
	user, exists := GetUserFromContext(c)
	if exists {
		userID = &user.ID
	}
	
	// Get post
	post, err := h.postService.GetPostByID(c, id, userID)
	if err != nil {
		if strings.Contains(err.Error(), "not found") {
			RespondWithError(c, http.StatusNotFound, "Post not found")
			return
		}
		RespondWithError(c, http.StatusInternalServerError, "Failed to get post: "+err.Error())
		return
	}
	
	c.JSON(http.StatusOK, post)
}

// ListPosts handles the retrieval of posts with pagination and filtering
// @Summary List posts
// @Description List posts with pagination and optional tag filtering
// @Tags posts
// @Produce json
// @Param limit query int false "Limit" default(10)
// @Param offset query int false "Offset" default(0)
// @Param tags query string false "Comma-separated list of tags"
// @Success 200 {array} models.PostResponse
// @Failure 500 {object} ErrorResponse
// @Router /api/v1/posts [get]
func (h *PostHandler) ListPosts(c *gin.Context) {
	// Parse pagination parameters
	limitStr := c.DefaultQuery("limit", "10")
	offsetStr := c.DefaultQuery("offset", "0")
	
	limit, err := strconv.Atoi(limitStr)
	if err != nil || limit < 1 {
		limit = 10
	}
	
	offset, err := strconv.Atoi(offsetStr)
	if err != nil || offset < 0 {
		offset = 0
	}
	
	// Parse tags parameter
	tagsStr := c.Query("tags")
	var tags []string
	if tagsStr != "" {
		tags = strings.Split(tagsStr, ",")
	}
	
	// Get user from context (if authenticated)
	var userID *uuid.UUID
	user, exists := GetUserFromContext(c)
	if exists {
		userID = &user.ID
	}
	
	// List posts
	posts, err := h.postService.ListPosts(c, limit, offset, tags, userID)
	if err != nil {
		RespondWithError(c, http.StatusInternalServerError, "Failed to list posts: "+err.Error())
		return
	}
	
	c.JSON(http.StatusOK, posts)
}

// UpdatePost handles the update of a post
// @Summary Update a post
// @Description Update a post by its ID
// @Tags posts
// @Accept json
// @Produce json
// @Param id path string true "Post ID"
// @Param post body models.CreatePostRequest true "Updated post data"
// @Success 200 {object} models.PostResponse
// @Failure 400 {object} ErrorResponse
// @Failure 401 {object} ErrorResponse
// @Failure 403 {object} ErrorResponse
// @Failure 404 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /api/v1/posts/{id} [put]
// @Security BearerAuth
func (h *PostHandler) UpdatePost(c *gin.Context) {
	// Get user from context
	user, exists := GetUserFromContext(c)
	if !exists {
		RespondWithError(c, http.StatusUnauthorized, "User not authenticated")
		return
	}
	
	// Parse post ID
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		RespondWithError(c, http.StatusBadRequest, "Invalid post ID")
		return
	}
	
	// Parse request body
	var req models.CreatePostRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		RespondWithError(c, http.StatusBadRequest, "Invalid request: "+err.Error())
		return
	}
	
	// Update post
	post, err := h.postService.UpdatePost(c, id, user.ID, &req)
	if err != nil {
		if strings.Contains(err.Error(), "not found") {
			RespondWithError(c, http.StatusNotFound, "Post not found")
			return
		}
		if strings.Contains(err.Error(), "unauthorized") {
			RespondWithError(c, http.StatusForbidden, "Not authorized to update this post")
			return
		}
		RespondWithError(c, http.StatusInternalServerError, "Failed to update post: "+err.Error())
		return
	}
	
	c.JSON(http.StatusOK, post)
}

// DeletePost handles the deletion of a post
// @Summary Delete a post
// @Description Delete a post by its ID
// @Tags posts
// @Param id path string true "Post ID"
// @Success 204 "No Content"
// @Failure 400 {object} ErrorResponse
// @Failure 401 {object} ErrorResponse
// @Failure 403 {object} ErrorResponse
// @Failure 404 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /api/v1/posts/{id} [delete]
// @Security BearerAuth
func (h *PostHandler) DeletePost(c *gin.Context) {
	// Get user from context
	user, exists := GetUserFromContext(c)
	if !exists {
		RespondWithError(c, http.StatusUnauthorized, "User not authenticated")
		return
	}
	
	// Parse post ID
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		RespondWithError(c, http.StatusBadRequest, "Invalid post ID")
		return
	}
	
	// Delete post
	err = h.postService.DeletePost(c, id, user.ID)
	if err != nil {
		if strings.Contains(err.Error(), "not found") {
			RespondWithError(c, http.StatusNotFound, "Post not found")
			return
		}
		if strings.Contains(err.Error(), "unauthorized") {
			RespondWithError(c, http.StatusForbidden, "Not authorized to delete this post")
			return
		}
		RespondWithError(c, http.StatusInternalServerError, "Failed to delete post: "+err.Error())
		return
	}
	
	c.Status(http.StatusNoContent)
}

// VotePost handles voting on a post
// @Summary Vote on a post
// @Description Upvote or downvote a post
// @Tags posts
// @Accept json
// @Produce json
// @Param id path string true "Post ID"
// @Param vote body models.VoteRequest true "Vote data"
// @Success 204 "No Content"
// @Failure 400 {object} ErrorResponse
// @Failure 401 {object} ErrorResponse
// @Failure 404 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /api/v1/posts/{id}/vote [post]
// @Security BearerAuth
func (h *PostHandler) VotePost(c *gin.Context) {
	// Get user from context
	user, exists := GetUserFromContext(c)
	if !exists {
		RespondWithError(c, http.StatusUnauthorized, "User not authenticated")
		return
	}
	
	// Parse post ID
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		RespondWithError(c, http.StatusBadRequest, "Invalid post ID")
		return
	}
	
	// Parse request body
	var req models.VoteRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		RespondWithError(c, http.StatusBadRequest, "Invalid request: "+err.Error())
		return
	}
	
	// Vote on post
	err = h.postService.VotePost(c, id, user.ID, &req)
	if err != nil {
		if strings.Contains(err.Error(), "not found") {
			RespondWithError(c, http.StatusNotFound, "Post not found")
			return
		}
		RespondWithError(c, http.StatusInternalServerError, "Failed to vote on post: "+err.Error())
		return
	}
	
	c.Status(http.StatusNoContent)
}

// VotePoll handles voting on a poll option
// @Summary Vote on a poll option
// @Description Vote on a poll option
// @Tags posts
// @Accept json
// @Produce json
// @Param id path string true "Poll ID"
// @Param vote body models.PollVoteRequest true "Poll vote data"
// @Success 204 "No Content"
// @Failure 400 {object} ErrorResponse
// @Failure 401 {object} ErrorResponse
// @Failure 404 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /api/v1/posts/polls/{id}/vote [post]
// @Security BearerAuth
func (h *PostHandler) VotePoll(c *gin.Context) {
	// Get user from context
	user, exists := GetUserFromContext(c)
	if !exists {
		RespondWithError(c, http.StatusUnauthorized, "User not authenticated")
		return
	}
	
	// Parse poll ID
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		RespondWithError(c, http.StatusBadRequest, "Invalid poll ID")
		return
	}
	
	// Parse request body
	var req models.PollVoteRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		RespondWithError(c, http.StatusBadRequest, "Invalid request: "+err.Error())
		return
	}
	
	// Vote on poll
	err = h.postService.VotePoll(c, id, user.ID, &req)
	if err != nil {
		if strings.Contains(err.Error(), "not found") {
			RespondWithError(c, http.StatusNotFound, "Poll not found")
			return
		}
		RespondWithError(c, http.StatusInternalServerError, "Failed to vote on poll: "+err.Error())
		return
	}
	
	c.Status(http.StatusNoContent)
}
