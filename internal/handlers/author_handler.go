package handlers

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"log"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/yuudantaa/golang-news-api/internal/models"
	"github.com/yuudantaa/golang-news-api/internal/repository"
)

type AuthorHandler struct {
	authorRepo *repository.AuthorRepository
}

func NewAuthorHandler(authorRepo *repository.AuthorRepository) *AuthorHandler {
	return &AuthorHandler{authorRepo: authorRepo}
}

type authorPayload struct {
	Name string `json:"name" binding:"required,min=2"`
}

func newAuthorID() (string, error) {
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

// CreateAuthor menangani POST /api/authors.
func (h *AuthorHandler) CreateAuthor(c *gin.Context) {
	var req authorPayload
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	id, err := newAuthorID()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "gagal membuat ID author"})
		return
	}

	author := &models.Author{ID: id, Name: req.Name}
	if err := h.authorRepo.CreateAuthor(c.Request.Context(), author); err != nil {
		log.Printf("gagal menyimpan author: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "gagal membuat author"})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message": "author berhasil dibuat",
		"data":    author,
	})
}

// GetAuthorByName menangani GET /api/authors/:name
func (h *AuthorHandler) GetAuthorByName(c *gin.Context) {
	name := c.Param("name")
	if name == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "nama author wajib diisi"})
		return
	}

	author, err := h.authorRepo.GetByName(c.Request.Context(), name)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "author tidak ditemukan"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "gagal mengambil author"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": author})
}

// GetAllAuthors menangani GET /api/authors?page=1&limit=10.
func (h *AuthorHandler) GetAllAuthors(c *gin.Context) {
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

	filter := models.AuthorFilter{
		Name:  c.Query("name"),
		Page:  page,
		Limit: limit,
	}

	authors, total, err := h.authorRepo.GetAllAuthors(c.Request.Context(), filter)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "gagal mengambil daftar author"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data": authors,
		"meta": gin.H{
			"page":        page,
			"limit":       limit,
			"total_items": total,
		},
	})
}

// GetAuthorByID menangani GET /api/authors/:id.
func (h *AuthorHandler) GetAuthorByID(c *gin.Context) {
	id := c.Param("id")
	if id == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "ID author wajib diisi"})
		return
	}

	author, err := h.authorRepo.GetById(c.Request.Context(), id)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "author tidak ditemukan"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "gagal mengambil author"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": author})
}
