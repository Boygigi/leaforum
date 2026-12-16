package service

import (
	"context"
	"errors"
	"fmt"
	"mime/multipart"
	"net/url"
	"path/filepath"
	"strings"
	"time"

	"github.com/aliyun/aliyun-oss-go-sdk/oss"
	"github.com/google/uuid"
	"github.com/spf13/viper"
)

// OSSServiceInterface defines the interface for OSS operations
type OSSServiceInterface interface {
	UploadFile(ctx context.Context, file *multipart.FileHeader) (string, error)
	UploadFiles(ctx context.Context, files []*multipart.FileHeader, maxFiles int) ([]string, error)
	DeleteFile(ctx context.Context, fileURL string) error
}

// OSSService handles file uploads to Aliyun OSS
type OSSService struct {
	client     *oss.Client
	bucket     *oss.Bucket
	bucketName string
	baseURL    string
}

// NewOSSService creates a new OSSService
func NewOSSService() (OSSServiceInterface, error) {
	endpoint := viper.GetString("oss.endpoint")
	accessKeyID := viper.GetString("oss.access_key_id")
	accessKeySecret := viper.GetString("oss.access_key_secret")
	bucketName := viper.GetString("oss.bucket_name")
	baseURL := viper.GetString("oss.base_url")
	region := viper.GetString("oss.region")
	if region == "" {
		region = inferOSSRegion(endpoint)
	}

	// Aliyun OSS requires V4 signatures for new buckets.
	clientOptions := make([]oss.ClientOption, 0, 2)
	if region != "" {
		clientOptions = append(clientOptions, oss.Region(region), oss.AuthVersion(oss.AuthV4))
	}

	// Create OSS client
	client, err := oss.New(endpoint, accessKeyID, accessKeySecret, clientOptions...)
	if err != nil {
		return nil, fmt.Errorf("failed to create OSS client: %w", err)
	}

	// Get bucket
	bucket, err := client.Bucket(bucketName)
	if err != nil {
		return nil, fmt.Errorf("failed to get bucket: %w", err)
	}

	return &OSSService{
		client:     client,
		bucket:     bucket,
		bucketName: bucketName,
		baseURL:    baseURL,
	}, nil
}

// UploadFile uploads a file to OSS
func (s *OSSService) UploadFile(ctx context.Context, file *multipart.FileHeader) (string, error) {
	// Open the uploaded file
	src, err := file.Open()
	if err != nil {
		return "", fmt.Errorf("failed to open file: %w", err)
	}
	defer src.Close()

	// Generate a unique filename
	fileExt := filepath.Ext(file.Filename)
	// Check file extension
	if !isValidImageExtension(fileExt) {
		return "", errors.New("invalid file type, only jpg, jpeg, png, gif, webp are allowed")
	}

	// Generate random filename with UUID
	filename := fmt.Sprintf("%s%s", uuid.New().String(), fileExt)
	// Organize files by date
	objectKey := fmt.Sprintf("articles/%s/%s", time.Now().Format("2006/01/02"), filename)

	// Upload the file to OSS
	err = s.bucket.PutObject(objectKey, src)
	if err != nil {
		return "", fmt.Errorf("failed to upload file to OSS: %w", err)
	}

	// Return the public URL of the uploaded file
	return fmt.Sprintf("%s/%s", s.baseURL, objectKey), nil
}

// UploadFiles uploads multiple files to OSS
func (s *OSSService) UploadFiles(ctx context.Context, files []*multipart.FileHeader, maxFiles int) ([]string, error) {
	if len(files) > maxFiles {
		return nil, fmt.Errorf("too many files, maximum allowed is %d", maxFiles)
	}

	urls := make([]string, 0, len(files))
	for _, file := range files {
		url, err := s.UploadFile(ctx, file)
		if err != nil {
			return nil, err
		}
		urls = append(urls, url)
	}

	return urls, nil
}

// DeleteFile deletes a file from OSS
func (s *OSSService) DeleteFile(ctx context.Context, fileURL string) error {
	// Extract object key from the URL
	objectKey, err := s.getObjectKeyFromURL(fileURL)
	if err != nil {
		return err
	}

	// Delete the file
	err = s.bucket.DeleteObject(objectKey)
	if err != nil {
		return fmt.Errorf("failed to delete file from OSS: %w", err)
	}

	return nil
}

// getObjectKeyFromURL extracts the object key from a file URL
func (s *OSSService) getObjectKeyFromURL(fileURL string) (string, error) {
	if !strings.HasPrefix(fileURL, s.baseURL) {
		return "", errors.New("URL does not belong to this OSS bucket")
	}

	objectKey := strings.TrimPrefix(fileURL, s.baseURL+"/")
	if objectKey == "" {
		return "", errors.New("invalid file URL")
	}

	return objectKey, nil
}

// isValidImageExtension checks if the file extension is an allowed image type
func isValidImageExtension(ext string) bool {
	ext = strings.ToLower(ext)
	allowedExtensions := map[string]bool{
		".jpg":  true,
		".jpeg": true,
		".png":  true,
		".gif":  true,
		".webp": true,
	}
	return allowedExtensions[ext]
}

// inferOSSRegion extracts cn-xxx from a standard public OSS endpoint.
func inferOSSRegion(endpoint string) string {
	endpoint = strings.TrimSpace(endpoint)
	if endpoint == "" {
		return ""
	}
	if !strings.Contains(endpoint, "://") {
		endpoint = "https://" + endpoint
	}

	u, err := url.Parse(endpoint)
	if err != nil {
		return ""
	}
	host := strings.ToLower(u.Hostname())
	if host == "" || host == "localhost" {
		return ""
	}
	host = strings.TrimPrefix(host, "oss-")
	if idx := strings.IndexByte(host, '.'); idx > 0 {
		host = host[:idx]
	}
	host = strings.TrimSuffix(host, "-internal")
	if !strings.Contains(host, "-") {
		return ""
	}
	return host
}
