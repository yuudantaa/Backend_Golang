package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"github.com/yuudantaa/golang-news-api/internal/models"
)

var ErsNotFound = errors.New("data tidak ditemukan")

type ArticleRepository struct {
	db *sql.DB
}

func NewArticleRepository(db *sql.DB) *ArticleRepository {
	return &ArticleRepository{db: db}
}

func (r *ArticleRepository) CreateArticle(ctx context.Context, article *models.Article) error {
	query := `
		INSERT INTO articles (id, title, body, author_id)
		VALUES ($1, $2, $3, $4)
		RETURNING id, created_at
	`
	err := r.db.QueryRowContext(ctx, query, article.ID, article.Title, article.Body, article.AuthorID).
		Scan(&article.ID, &article.CreatedAt)
	if err != nil {
		return fmt.Errorf("gagal insert article: %w", err)
	}
	return nil
}

func (r *ArticleRepository) GetByTitle(ctx context.Context, title string) (*models.Article, error) {
	query := `
		SELECT id, title, body, author_id, created_at
		FROM articles
		WHERE title = $1
	`
	var a models.Article
	err := r.db.QueryRowContext(ctx, query, title).Scan(
		&a.ID, &a.Title, &a.Body, &a.AuthorID, &a.CreatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErsNotFound
		}
		return nil, fmt.Errorf("gagal query article by title: %w", err)
	}
	return &a, nil
}

// GetAll mengambil daftar article dengan Full-Text Search, Filter Author, dan Pagination
func (r *ArticleRepository) GetAll(ctx context.Context, filter models.ArticleFilter) ([]models.Article, int, error) {
	var conditions []string
	var args []interface{}
	argIdx := 1

	// Base query selalu melakukan JOIN untuk mengakomodasi filter author
	baseFrom := "FROM articles a JOIN authors au ON a.author_id = au.id"

	if filter.Query != "" {
		// Menggunakan websearch_to_tsquery untuk parsing keyword yang aman
		conditions = append(conditions, fmt.Sprintf("a.search_vector @@ websearch_to_tsquery('simple', $%d)", argIdx))
		args = append(args, filter.Query)
		argIdx++
	}

	if filter.Author != "" {
		// Filter berdasarkan nama author (case-insensitive)
		conditions = append(conditions, fmt.Sprintf("au.name ILIKE $%d", argIdx))
		args = append(args, filter.Author)
		argIdx++
	}

	whereClause := ""
	if len(conditions) > 0 {
		whereClause = "WHERE " + strings.Join(conditions, " AND ")
	}

	// 1. Hitung total data
	var total int
	countQuery := fmt.Sprintf("SELECT COUNT(*) %s %s", baseFrom, whereClause)
	if err := r.db.QueryRowContext(ctx, countQuery, args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	// 2. Query data utama dengan LIMIT dan OFFSET
	offset := (filter.Page - 1) * filter.Limit
	// Sorting selalu menggunakan created_at DESC (newest first)
	dataQuery := fmt.Sprintf(`
		SELECT a.id, a.title, a.body, a.author_id, a.created_at
		%s
		%s
		ORDER BY a.created_at DESC
		LIMIT $%d OFFSET $%d
	`, baseFrom, whereClause, argIdx, argIdx+1)

	argsWithPagination := append(args, filter.Limit, offset)
	rows, err := r.db.QueryContext(ctx, dataQuery, argsWithPagination...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	articles := make([]models.Article, 0)
	for rows.Next() {
		var a models.Article
		if err := rows.Scan(
			&a.ID, &a.Title, &a.Body, &a.AuthorID, &a.CreatedAt,
		); err != nil {
			return nil, 0, err
		}
		articles = append(articles, a)
	}

	if err := rows.Err(); err != nil {
		return nil, 0, err
	}

	return articles, total, nil
}

func (r *ArticleRepository) UpdateArticle(ctx context.Context, article *models.Article) error {
	query := `
		UPDATE articles
		SET title = $2, body = $3, author_id = $4
		WHERE id = $1
		RETURNING id, created_at
	`
	err := r.db.QueryRowContext(ctx, query, article.ID, article.Title, article.Body, article.AuthorID).
		Scan(&article.ID, &article.CreatedAt)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return sql.ErrNoRows
		}
		return fmt.Errorf("gagal update article: %w", err)
	}
	return nil
}
