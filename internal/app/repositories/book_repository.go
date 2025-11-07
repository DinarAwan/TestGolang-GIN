package repositories

import (
	"gin-api/internal/app/models" // Sesuaikan dengan nama modul Anda
	"gorm.io/gorm"
)

// Definisikan Interface (kontrak) untuk repository
type BookRepository interface {
	FindAll() ([]models.Book, error)
	FindByID(ID int) (models.Book, error)
	Create(book models.Book) (models.Book, error)
	Update(book models.Book) (models.Book, error)
	Delete(book models.Book) (models.Book, error)
}

// Struct implementasi dari interface
type bookRepository struct {
	db *gorm.DB
}

// Constructor untuk membuat instance repository baru
func NewBookRepository(db *gorm.DB) *bookRepository {
	return &bookRepository{db}
}

// Implementasi method interface
func (r *bookRepository) FindAll() ([]models.Book, error) {
	var books []models.Book
	err := r.db.Find(&books).Error
	return books, err
}

func (r *bookRepository) FindByID(ID int) (models.Book, error) {
	var book models.Book
	err := r.db.First(&book, ID).Error
	return book, err
}

func (r *bookRepository) Create(book models.Book) (models.Book, error) {
	err := r.db.Create(&book).Error
	return book, err
}

func (r *bookRepository) Update(book models.Book) (models.Book, error) {
	err := r.db.Save(&book).Error
	return book, err
}

func (r *bookRepository) Delete(book models.Book) (models.Book, error) {
	err := r.db.Delete(&book).Error
	return book, err
}