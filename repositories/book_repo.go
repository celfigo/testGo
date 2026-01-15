package repositories

import "testGo/models"

// 1. INTERFACE (C# -> public interface IBookRepository)
type BookRepository interface {
	GetAll() []models.Book
	Add(book models.Book)
}

// 2. CONCRETE STRUCT (C# -> public class MemoryBookRepository)
// Bu struct boş olabilir, amacı metotları tutmak.
type memoryRepo struct {
	books []models.Book
}

// 3. CONSTRUCTOR (Factory Pattern)
// Go'da constructor yoktur, "New..." ile başlayan fonksiyonlar yazarız.
// Geriye Interface dönebiliriz veya pointer dönebiliriz.
func NewMemoryRepo() BookRepository {
	return &memoryRepo{
		books: []models.Book{
			{ID: "1", Title: "Go Interface", Author: "Rob Pike"},
			{ID: "2", Title: "Dependency Injection", Author: "Martin Fowler"},
		},
	}
}

// 4. IMPLEMENTATION
// (r *memoryRepo) kısmı "Receiver"dır. C#'taki "this" keyword'üne benzer.
// Bu fonksiyonu memoryRepo struct'ına bağlar.

func (r *memoryRepo) GetAll() []models.Book {
	return r.books
}

func (r *memoryRepo) Add(book models.Book) {
	r.books = append(r.books, book)
}
