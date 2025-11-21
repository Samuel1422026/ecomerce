package utils

import (
	"crypto/md5"
	"encoding/hex"
	"fmt"
	"io"
	"mime/multipart"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// FileService handles file operations
type FileService struct {
	UploadDir string
}

// NewFileService creates a new file service instance
func NewFileService() *FileService {
	return &FileService{
		UploadDir: "uploads",
	}
}

// GenerateFileName generates a unique file name
func (fs *FileService) GenerateFileName(originalName string) string {
	ext := filepath.Ext(originalName)
	name := strings.TrimSuffix(originalName, ext)

	// Create hash from name and timestamp
	timestamp := time.Now().UnixNano()
	hash := md5.Sum([]byte(fmt.Sprintf("%s%d", name, timestamp)))
	hashStr := hex.EncodeToString(hash[:])

	return fmt.Sprintf("%s%s", hashStr, ext)
}

// SaveUploadedFile saves an uploaded file
func (fs *FileService) SaveUploadedFile(file *multipart.FileHeader, subDir string) (string, error) {
	// Create directory if not exists
	uploadPath := filepath.Join(fs.UploadDir, subDir)
	if err := os.MkdirAll(uploadPath, 0755); err != nil {
		return "", fmt.Errorf("failed to create upload directory: %v", err)
	}

	// Generate unique file name
	fileName := fs.GenerateFileName(file.Filename)
	filePath := filepath.Join(uploadPath, fileName)

	// Save file
	src, err := file.Open()
	if err != nil {
		return "", fmt.Errorf("failed to open uploaded file: %v", err)
	}
	defer src.Close()

	dst, err := os.Create(filePath)
	if err != nil {
		return "", fmt.Errorf("failed to create file: %v", err)
	}
	defer dst.Close()

	if _, err = io.Copy(dst, src); err != nil {
		return "", fmt.Errorf("failed to save file: %v", err)
	}

	return filePath, nil
}

// GetAllowedImageTypes returns allowed image MIME types
func (fs *FileService) GetAllowedImageTypes() []string {
	return []string{
		"image/jpeg",
		"image/jpg",
		"image/png",
		"image/gif",
		"image/webp",
	}
}

// ValidateFileType checks if file type is allowed
func (fs *FileService) ValidateFileType(file *multipart.FileHeader, allowedTypes []string) bool {
	fileType := file.Header.Get("Content-Type")

	for _, allowedType := range allowedTypes {
		if fileType == allowedType {
			return true
		}
	}
	return false
}

// ValidateFileSize checks if file size is within limit
func (fs *FileService) ValidateFileSize(file *multipart.FileHeader, maxSize int64) bool {
	return file.Size <= maxSize
}

// DeleteFile deletes a file
func (fs *FileService) DeleteFile(filePath string) error {
	if _, err := os.Stat(filePath); os.IsNotExist(err) {
		return nil // File doesn't exist, nothing to delete
	}
	return os.Remove(filePath)
}

// GetFileSize returns file size in human readable format
func (fs *FileService) GetFileSize(size int64) string {
	const unit = 1024
	if size < unit {
		return fmt.Sprintf("%d B", size)
	}
	div, exp := int64(unit), 0
	for n := size / unit; n >= unit; n /= unit {
		div *= unit
		exp++
	}
	return fmt.Sprintf("%.1f %cB", float64(size)/float64(div), "KMGTPE"[exp])
}
