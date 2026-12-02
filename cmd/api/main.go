package main

import (
	"log"
	"os"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
	"github.com/yuudantaa/golang-news-api/internal/database"
	"github.com/yuudantaa/golang-news-api/internal/handlers"
	"github.com/yuudantaa/golang-news-api/internal/repository"
)

func main() {
	// 1. Muat variabel environment dari file .env
	if err := godotenv.Load(); err != nil {
		log.Println("Info: file .env tidak ditemukan, menggunakan environment sistem")
	}

	dbURL := os.Getenv("DATABASE_URL")
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	// 2. Hubungkan ke PostgreSQL menggunakan database/sql standar
	db, err := database.NewPostgresDB(dbURL)
	if err != nil {
		log.Fatalf("Gagal terhubung ke database: %v", err)
	}
	defer db.Close()
	log.Println("Berhasil terhubung ke PostgreSQL (database/sql)")

	// 3. Inisialisasi Repository & Handler (Dependency Injection)
	authorRepo := repository.NewAuthorRepository(db)
	authorHandler := handlers.NewAuthorHandler(authorRepo)
	articleRepo := repository.NewArticleRepository(db)
	articleHandler := handlers.NewArticleHandler(articleRepo)

	// 4. Konfigurasi Router Gin
	r := gin.Default()

	api := r.Group("/api")
	{

		api.POST("/authors", authorHandler.CreateAuthor)
		api.GET("/authors", authorHandler.GetAllAuthors)
		api.GET("/authors/name/:name", authorHandler.GetAuthorByName)
		api.GET("/authors/:id", authorHandler.GetAuthorByID)

		api.POST("/articles", articleHandler.CreateArticle)
		api.GET("/articles", articleHandler.GetAllArticles)
		api.GET("/articles/title/:title", articleHandler.GetArticleByTitle)
		api.PUT("/articles/:id", articleHandler.UpdateArticle)
	}

	log.Printf("Server berjalan di http://localhost:%s", port)
	if err := r.Run(":" + port); err != nil {
		log.Fatalf("Server gagal dijalankan: %v", err)
	}
}
