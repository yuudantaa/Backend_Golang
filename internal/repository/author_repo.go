package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"github.com/yuudantaa/golang-news-api/internal/models"
)

var ErrNotFound = errors.New("data tidak ditemukan")

type AuthorRepository struct {
	db *sql.DB
}

func NewAuthorRepository(db *sql.DB) *AuthorRepository {
	return &AuthorRepository{db: db}
}

// CreateAuthor menyimpan author baru dengan ID yang sudah dibuat handler.
func (r *AuthorRepository) CreateAuthor(ctx context.Context, author *models.Author) error {
	query := `
		INSERT INTO authors (id, name)
		VALUES ($1, $2)
		RETURNING id
	`
	err := r.db.QueryRowContext(ctx, query, author.ID, author.Name).
		Scan(&author.ID)
	if err != nil {
		return fmt.Errorf("gagal insert author: %w", err)
	}
	return nil
}

// GetAllAuthors mengambil daftar author dengan pencarian nama dan pagination.
func (r *AuthorRepository) GetAllAuthors(ctx context.Context, filter models.AuthorFilter) ([]models.Author, int, error) {
	var conditions []string
	var args []interface{}
	argIdx := 1

	if filter.Name != "" {
		conditions = append(conditions, fmt.Sprintf("(name ILIKE $%d )", argIdx))
		args = append(args, "%"+filter.Name+"%")
		argIdx++
	}

	whereClause := ""
	if len(conditions) > 0 {
		whereClause = "WHERE " + strings.Join(conditions, " AND ")
	}

	// 1. Hitung total data untuk metadata pagination
	var total int
	countQuery := fmt.Sprintf("SELECT COUNT(*) FROM authors %s", whereClause)
	if err := r.db.QueryRowContext(ctx, countQuery, args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	// 2. Query data utama dengan LIMIT dan OFFSET
	offset := (filter.Page - 1) * filter.Limit
	dataQuery := fmt.Sprintf(`
		SELECT id, name
		FROM authors
		%s
		ORDER BY name ASC, id ASC
		LIMIT $%d OFFSET $%d
	`, whereClause, argIdx, argIdx+1)

	argsWithPagination := append(args, filter.Limit, offset)
	rows, err := r.db.QueryContext(ctx, dataQuery, argsWithPagination...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	events := make([]models.Author, 0)
	for rows.Next() {
		var ev models.Author
		if err := rows.Scan(
			&ev.ID, &ev.Name,
		); err != nil {
			return nil, 0, err
		}
		events = append(events, ev)
	}

	if err := rows.Err(); err != nil {
		return nil, 0, err
	}

	return events, total, nil
}

// GetByName mencari author berdasarkan nama
func (r *AuthorRepository) GetByName(ctx context.Context, name string) (*models.Author, error) {
	query := `
		SELECT id, name
		FROM authors
		WHERE name = $1
	`
	var a models.Author
	err := r.db.QueryRowContext(ctx, query, name).Scan(
		&a.ID, &a.Name,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("gagal query author by name: %w", err)
	}
	return &a, nil
}

// GetById mencari author berdasarkan ID
func (r *AuthorRepository) GetById(ctx context.Context, id string) (*models.Author, error) {
	query := `
		SELECT id, name
		FROM authors
		WHERE id = $1
	`
	var a models.Author
	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&a.ID, &a.Name,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("gagal query author by id: %w", err)
	}
	return &a, nil
}
