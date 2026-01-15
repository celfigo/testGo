package main

import (
	"testGo/handlers"
	"testGo/repositories"

	"github.com/gin-gonic/gin"
)

func main() {
	r := gin.Default()

	// 1. DEPENDENCY INJECTION ZİNCİRİ
	// Önce Repo'yu oluştur
	bookRepo := repositories.NewMemoryRepo()

	// Sonra Handler'a Repo'yu ver (Inject et)
	bookHandler := handlers.NewBookHandler(bookRepo)

	api := r.Group("/api")
	{
		// 2. METHOD REFERANSLARI
		// Artık 'handlers.GetBooks' değil, oluşturduğumuz instance'ın metotlarını veriyoruz.
		api.GET("/books", bookHandler.GetBooks)
		api.POST("/books", bookHandler.CreateBook)
	}

	r.Run()
}
