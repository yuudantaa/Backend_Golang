package handlers

import (
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"errors"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/yuudantaa/golang-news-api/internal/models"
	"github.com/yuudantaa/golang-news-api/internal/repository"
)

type ArticleHandler struct {
	articleRepo *repository.ArticleRepository
}

func NewArticleHandler(articleRepo *repository.ArticleRepository) *ArticleHandler {
	return &ArticleHandler{articleRepo: articleRepo}
}

type articlePayload struct {
	Title    string `json:"title" binding:"required,min=2"`
	Body     string `json:"body" binding:"required,min=10"`
	AuthorID string `json:"author_id" binding:"required"`
}

func newArticleID() (string, error) {
	var id [16]byte
	if _, err := rand.Read(id[:]); err != nil {
		return "", err
	}

	id[6] = (id[6] & 0x0f) | 0x40
	id[8] = (id[8] & 0x3f) | 0x80
	encoded := hex.EncodeToString(id[:])

	return encoded[:8] + "-" + encoded[8:12] + "-" + encoded[12:16] + "-" +
		encoded[16:20] + "-" + encoded[20:], nil
}

// CreateArticle menangani POST /api/articles.
func (h *ArticleHandler) CreateArticle(c *gin.Context) {
	var req articlePayload
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	id, err := newArticleID()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "gagal membuat ID article"})
		return
	}

	article := &models.Article{ID: id, Title: req.Title, Body: req.Body, AuthorID: req.AuthorID}
	if err := h.articleRepo.CreateArticle(c.Request.Context(), article); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "gagal membuat article"})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message": "article berhasil dibuat",
		"data":    article,
	})
}

// GetArticleByTitle menangani GET /api/articles/title/:title.
func (h *ArticleHandler) GetArticleByTitle(c *gin.Context) {
	title := c.Param("title")
	if title == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "title article wajib diisi"})
		return
	}

	article, err := h.articleRepo.GetByTitle(c.Request.Context(), title)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "article tidak ditemukan"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "gagal mengambil article"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": article})
}

// GetAllArticles menangani GET /api/articles?page=1&limit=10.
func (h *ArticleHandler) GetAllArticles(c *gin.Context) {
	page := 1
	if value := c.Query("page"); value != "" {
		parsed, err := strconv.Atoi(value)
		if err != nil || parsed < 1 {
			c.JSON(http.StatusBadRequest, gin.H{"error": "page harus berupa angka lebih dari 0"})
			return
		}
		page = parsed
	}

	limit := 100
	if value := c.Query("limit"); value != "" {
		parsed, err := strconv.Atoi(value)
		if err != nil || parsed < 1 || parsed > 100 {
			c.JSON(http.StatusBadRequest, gin.H{"error": "limit harus berupa angka antara 1 dan 100"})
			return
		}
		limit = parsed
	}

	// Menangkap parameter query & author sesuai requirement
	filter := models.ArticleFilter{
		Query:  c.Query("query"),
		Author: c.Query("author"),
		Page:   page,
		Limit:  limit,
	}

	articles, total, err := h.articleRepo.GetAll(c.Request.Context(), filter)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "gagal mengambil daftar article"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data": articles,
		"meta": gin.H{
			"page":        page,
			"limit":       limit,
			"total_items": total,
		},
	})
}

// UpdateArticle menangani PUT /api/articles/:id.
func (h *ArticleHandler) UpdateArticle(c *gin.Context) {
	id := c.Param("id")
	if id == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "ID article wajib diisi"})
		return
	}

	var req articlePayload
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	article := &models.Article{
		ID:       id,
		Title:    req.Title,
		Body:     req.Body,
		AuthorID: req.AuthorID,
	}
	if err := h.articleRepo.UpdateArticle(c.Request.Context(), article); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			c.JSON(http.StatusNotFound, gin.H{"error": "article tidak ditemukan"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "gagal memperbarui article"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "article berhasil diperbarui",
		"data":    article,
	})
}
