package services

import (
	"gin-api/internal/app/dto"       // Sesuaikan dengan nama modul Anda
	"gin-api/internal/app/models"    // Sesuaikan dengan nama modul Anda
	"gin-api/internal/app/repositories" // Sesuaikan dengan nama modul Anda
)

// Interface Service
type BookService interface {
	FindAll() ([]models.Book, error)
	FindByID(ID int) (models.Book, error)
	Create(bookDTO dto.CreateBookDTO) (models.Book, error)
	Update(ID int, bookDTO dto.UpdateBookDTO) (models.Book, error)
	Delete(ID int) (models.Book, error)
}

// Implementasi Service
type bookService struct {
	bookRepository repositories.BookRepository
}

// Constructor
func NewBookService(r repositories.BookRepository) *bookService {
	return &bookService{r}
}

func (s *bookService) FindAll() ([]models.Book, error) {
	return s.bookRepository.FindAll()
}

func (s *bookService) FindByID(ID int) (models.Book, error) {
	return s.bookRepository.FindByID(ID)
}

func (s *bookService) Create(bookDTO dto.CreateBookDTO) (models.Book, error) {
	// Konversi DTO ke Model
	book := models.Book{
		Title:  bookDTO.Title,
		Author: bookDTO.Author,
	}
	return s.bookRepository.Create(book)
}

func (s *bookService) Update(ID int, bookDTO dto.UpdateBookDTO) (models.Book, error) {
	// 1. Cari buku dulu
	book, err := s.bookRepository.FindByID(ID)
	if err != nil {
		return book, err
	}

	// 2. Update field
	book.Title = bookDTO.Title
	book.Author = bookDTO.Author

	// 3. Simpan perubahan
	return s.bookRepository.Update(book)
}

func (s *bookService) Delete(ID int) (models.Book, error) {
	// 1. Cari buku
	book, err := s.bookRepository.FindByID(ID)
	if err != nil {
		return book, err
	}
	// 2. Hapus
	return s.bookRepository.Delete(book)
}