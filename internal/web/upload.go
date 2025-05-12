package web

import (
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/inannan423/leaforum/internal/service"
)

const maxArticleImages = 9

// UploadHandler handles file upload requests
type UploadHandler struct {
	svc service.OSSServiceInterface
}

// NewUploadHandler creates a new UploadHandler
func NewUploadHandler(svc service.OSSServiceInterface) *UploadHandler {
	return &UploadHandler{
		svc: svc,
	}
}

// RegisterRoutes registers the upload routes
func (h *UploadHandler) RegisterRoutes(server *gin.Engine) {
	g := server.Group("/upload")
	g.POST("/article/image", h.UploadArticleImage)
	g.POST("/article/images", h.UploadArticleImages)
}

// UploadArticleImage handles single image upload for article
func (h *UploadHandler) UploadArticleImage(c *gin.Context) {
	// Get the user ID from the context
	_, exists := c.Get("userID")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
		return
	}

	// Get the file from the request
	file, err := c.FormFile("image")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "No image file uploaded"})
		return
	}

	// Check file size (10MB limit)
	if file.Size > 10*1024*1024 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "File too large (max 10MB)"})
		return
	}

	// Upload the file to OSS
	url, err := h.svc.UploadFile(c, file)
	if err != nil {
		fmt.Println("Failed to upload file:", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to upload file"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"url": url,
	})
}

// UploadArticleImages handles multiple images upload for article
func (h *UploadHandler) UploadArticleImages(c *gin.Context) {
	// Get the user ID from the context
	_, exists := c.Get("userID")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
		return
	}

	// Parse multipart form
	form, err := c.MultipartForm()
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid form data"})
		return
	}

	// Get the files from the form
	files := form.File["images"]
	if len(files) == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "No image files uploaded"})
		return
	}

	// Check file count
	if len(files) > maxArticleImages {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": fmt.Sprintf("Too many files, maximum %d allowed", maxArticleImages),
		})
		return
	}

	// Check each file size
	for _, file := range files {
		if file.Size > 10*1024*1024 {
			c.JSON(http.StatusBadRequest, gin.H{"error": "File too large (max 10MB per file)"})
			return
		}
	}

	// Upload files to OSS
	urls, err := h.svc.UploadFiles(c, files, maxArticleImages)
	if err != nil {
		fmt.Println("Failed to upload files:", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to upload files"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"urls": urls,
	})
}
