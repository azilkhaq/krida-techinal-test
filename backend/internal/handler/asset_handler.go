package handler

import (
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"asset-management/internal/domain"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

var allowedImageExts = map[string]bool{
	".jpg": true, ".jpeg": true, ".png": true, ".gif": true, ".webp": true,
}

var allowedDocExts = map[string]bool{
	".pdf": true, ".doc": true, ".docx": true, ".xls": true, ".xlsx": true,
}

const maxFileSize = 10 << 20 // 10MB

func (h *Handler) GetAssets(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))
	categoryID, _ := strconv.ParseUint(c.Query("category_id"), 10, 32)
	locationID, _ := strconv.ParseUint(c.Query("location_id"), 10, 32)

	filter := domain.AssetFilter{
		Page:       page,
		Limit:      limit,
		Search:     c.Query("search"),
		CategoryID: uint(categoryID),
		LocationID: uint(locationID),
		Status:     c.Query("status"),
		Condition:  c.Query("condition"),
	}

	assets, total, err := h.asset.GetAll(filter)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data":  assets,
		"total": total,
		"page":  page,
		"limit": limit,
	})
}

func (h *Handler) GetAsset(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}

	asset, err := h.asset.GetByID(uint(id))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "asset not found"})
		return
	}

	c.JSON(http.StatusOK, asset)
}

func (h *Handler) CreateAsset(c *gin.Context) {
	var req domain.AssetRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	asset, err := h.asset.Create(req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, asset)
}

func (h *Handler) UpdateAsset(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}

	var req domain.AssetRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	asset, err := h.asset.Update(uint(id), req)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, asset)
}

func (h *Handler) DeleteAsset(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}

	if err := h.asset.Delete(uint(id)); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "asset deleted"})
}

func (h *Handler) GetAssetStats(c *gin.Context) {
	stats, err := h.asset.GetStats()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, stats)
}

func (h *Handler) UploadAssetImage(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}

	uploadType := c.DefaultPostForm("type", "image") // "image" or "document"
	if uploadType != "image" && uploadType != "document" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "type must be 'image' or 'document'"})
		return
	}

	file, err := c.FormFile("file")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "file is required"})
		return
	}

	if file.Size > maxFileSize {
		c.JSON(http.StatusBadRequest, gin.H{"error": "file size exceeds 10MB limit"})
		return
	}

	ext := strings.ToLower(filepath.Ext(file.Filename))
	if uploadType == "image" {
		if !allowedImageExts[ext] {
			c.JSON(http.StatusBadRequest, gin.H{"error": "allowed image formats: jpg, jpeg, png, gif, webp"})
			return
		}
	} else {
		if !allowedDocExts[ext] {
			c.JSON(http.StatusBadRequest, gin.H{"error": "allowed document formats: pdf, doc, docx, xls, xlsx"})
			return
		}
	}

	fileName := uuid.New().String() + ext
	tempPath := filepath.Join(os.TempDir(), fileName)

	if err := c.SaveUploadedFile(file, tempPath); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to save file"})
		return
	}

	if err := h.asset.QueueUpload(uint(id), fileName, tempPath, uploadType); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to queue upload"})
		return
	}

	c.JSON(http.StatusAccepted, gin.H{
		"message":   "file upload queued",
		"file_name": fileName,
		"type":      uploadType,
	})
}

func (h *Handler) GetAssetFile(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}

	fileType := c.DefaultQuery("type", "image")

	url, err := h.asset.GetFileURL(uint(id), fileType)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "file not found"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"url": url})
}
