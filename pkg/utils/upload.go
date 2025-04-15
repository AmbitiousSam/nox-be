package utils

import (
	"fmt"
	"io"
	"mime/multipart"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/google/uuid"
)

// FileUploader defines the interface for file uploading
type FileUploader interface {
	Upload(file *multipart.FileHeader) (string, error)
}

// LocalFileUploader implements FileUploader interface for local file storage
type LocalFileUploader struct {
	UploadDir string
	BaseURL   string
}

// NewLocalFileUploader creates a new local file uploader
func NewLocalFileUploader(uploadDir, baseURL string) *LocalFileUploader {
	return &LocalFileUploader{
		UploadDir: uploadDir,
		BaseURL:   baseURL,
	}
}

// Upload uploads a file to local storage
func (u *LocalFileUploader) Upload(file *multipart.FileHeader) (string, error) {
	// Create upload directory if it doesn't exist
	if err := os.MkdirAll(u.UploadDir, 0755); err != nil {
		return "", fmt.Errorf("failed to create upload directory: %w", err)
	}

	// Generate unique filename
	ext := filepath.Ext(file.Filename)
	filename := fmt.Sprintf("%s-%s%s", time.Now().Format("20060102"), uuid.New().String(), ext)
	
	// Create subdirectory based on current date
	dateDir := time.Now().Format("2006/01/02")
	fullDir := filepath.Join(u.UploadDir, dateDir)
	
	if err := os.MkdirAll(fullDir, 0755); err != nil {
		return "", fmt.Errorf("failed to create date directory: %w", err)
	}
	
	fullPath := filepath.Join(fullDir, filename)
	
	// Open source file
	src, err := file.Open()
	if err != nil {
		return "", fmt.Errorf("failed to open uploaded file: %w", err)
	}
	defer src.Close()
	
	// Create destination file
	dst, err := os.Create(fullPath)
	if err != nil {
		return "", fmt.Errorf("failed to create destination file: %w", err)
	}
	defer dst.Close()
	
	// Copy file contents
	if _, err = io.Copy(dst, src); err != nil {
		return "", fmt.Errorf("failed to copy file contents: %w", err)
	}
	
	// Return URL to the file
	urlPath := filepath.Join(dateDir, filename)
	urlPath = strings.ReplaceAll(urlPath, "\\", "/") // For Windows compatibility
	
	return fmt.Sprintf("%s/%s", u.BaseURL, urlPath), nil
}

// ValidateFileType validates if the file type is allowed
func ValidateFileType(filename string, allowedTypes []string) bool {
	ext := strings.ToLower(filepath.Ext(filename))
	if ext == "" {
		return false
	}
	
	// Remove the dot from extension
	ext = ext[1:]
	
	for _, t := range allowedTypes {
		if t == ext {
			return true
		}
	}
	
	return false
}

// ValidateFileSize validates if the file size is within the limit
func ValidateFileSize(size int64, maxSize int64) bool {
	return size <= maxSize
}
