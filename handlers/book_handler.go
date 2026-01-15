package handlers

import (
	"net/http"
	"testGo/models"
	"testGo/repositories"

	"github.com/gin-gonic/gin"
)

// 1. HANDLER STRUCT (Controller Class)
// C# -> public class BookHandler : Controller { private readonly IBookRepository _repo; }
type BookHandler struct {
	repo repositories.BookRepository
}

// 2. CONSTRUCTOR (Dependency Injection burada oluyor)
func NewBookHandler(r repositories.BookRepository) *BookHandler {
	return &BookHandler{
		repo: r,
	}
}

// 3. METHODS (Actions)
// (h *BookHandler) sayesinde artık 'h.repo' diyerek repository'e erişebiliriz.

func (h *BookHandler) GetBooks(c *gin.Context) {
	// Artık global paketten değil, inject edilen instance'dan çağırıyoruz
	data := h.repo.GetAll()
	c.JSON(http.StatusOK, data)
}

func (h *BookHandler) CreateBook(c *gin.Context) {
	var newBook models.Book

	if err := c.ShouldBindJSON(&newBook); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	h.repo.Add(newBook)
	c.JSON(http.StatusCreated, newBook)
}
