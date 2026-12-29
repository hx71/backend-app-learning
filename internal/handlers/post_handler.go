package handlers

import (
	"errors"
	"net/http"
	"strconv"
	"strings"

	"app-learning-backend/internal/middleware"
	"app-learning-backend/internal/models"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type PostHandler struct {
	DB *gorm.DB
}

type postRequest struct {
	Title   string `json:"title" binding:"required,min=3,max=200"`
	Content string `json:"content" binding:"required,min=5"`
}

// GetAll (Public) menampilkan semua artikel dari yang terbaru.
func (h *PostHandler) GetAll(c *gin.Context) {
	var posts []models.Post
	query := h.DB.Preload("Author").Order("created_at DESC")

	if search := strings.TrimSpace(c.Query("q")); search != "" {
		like := "%" + strings.ToLower(search) + "%"
		query = query.Where("LOWER(title) LIKE ? OR LOWER(content) LIKE ?", like, like)
	}

	if err := query.Find(&posts).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "gagal mengambil daftar artikel"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": posts})
}

// GetByID (Public) menampilkan detail satu artikel.
func (h *PostHandler) GetByID(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "id artikel tidak valid"})
		return
	}

	var post models.Post
	if err := h.DB.Preload("Author").First(&post, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "artikel tidak ditemukan"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "gagal mengambil detail artikel"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": post})
}

// Create (Protected) membuat artikel baru atas nama user yang login.
func (h *PostHandler) Create(c *gin.Context) {
	var req postRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	userID := c.GetUint(middleware.ContextUserIDKey)

	post := models.Post{
		Title:   strings.TrimSpace(req.Title),
		Content: strings.TrimSpace(req.Content),
		UserID:  userID,
	}

	if err := h.DB.Create(&post).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "gagal membuat artikel"})
		return
	}

	h.DB.Preload("Author").First(&post, post.ID)

	c.JSON(http.StatusCreated, gin.H{
		"message": "artikel berhasil dibuat",
		"data":    post,
	})
}

// Update (Protected) mengubah artikel milik sendiri.
func (h *PostHandler) Update(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "id artikel tidak valid"})
		return
	}

	var req postRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	var post models.Post
	if err := h.DB.First(&post, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "artikel tidak ditemukan"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "gagal mengambil artikel"})
		return
	}

	userID := c.GetUint(middleware.ContextUserIDKey)
	if post.UserID != userID {
		c.JSON(http.StatusForbidden, gin.H{"error": "kamu tidak berhak mengubah artikel ini"})
		return
	}

	post.Title = strings.TrimSpace(req.Title)
	post.Content = strings.TrimSpace(req.Content)

	if err := h.DB.Save(&post).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "gagal memperbarui artikel"})
		return
	}

	h.DB.Preload("Author").First(&post, post.ID)

	c.JSON(http.StatusOK, gin.H{
		"message": "artikel berhasil diperbarui",
		"data":    post,
	})
}

// Delete (Protected) menghapus artikel milik sendiri.
func (h *PostHandler) Delete(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "id artikel tidak valid"})
		return
	}

	var post models.Post
	if err := h.DB.First(&post, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "artikel tidak ditemukan"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "gagal mengambil artikel"})
		return
	}

	userID := c.GetUint(middleware.ContextUserIDKey)
	if post.UserID != userID {
		c.JSON(http.StatusForbidden, gin.H{"error": "kamu tidak berhak menghapus artikel ini"})
		return
	}

	if err := h.DB.Delete(&post).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "gagal menghapus artikel"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "artikel berhasil dihapus"})
}
