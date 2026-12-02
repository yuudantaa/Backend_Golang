package models

import "time"

// author merepresentasikan baris pada tabel authors (tanpa tag gorm)
type Author struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

// article merepresentasikan baris pada tabel articles (tanpa tag gorm)
type Article struct {
	ID        string    `json:"id"`
	AuthorID  string    `json:"author_id"`
	Title     string    `json:"title"`
	Body      string    `json:"body"`
	CreatedAt time.Time `json:"created_at"`
}

type ArticleFilter struct {
	Query  string
	Author string
	Page   int
	Limit  int
}

type AuthorFilter struct {
	Name  string
	Page  int
	Limit int
}
