package controllers

import (
	"gin-api/internal/app/dto"      // Sesuaikan
	"gin-api/internal/app/services" // Sesuaikan
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

// Controller struct (punya dependensi ke Service)
type BookController struct {
	bookService services.BookService
}

// Constructor
func NewBookController(s services.BookService) *BookController {
	return &BookController{s}
}

// --- Handler Functions (sekarang adalah method dari struct) ---

func (ctrl *BookController) CreateBook(c *gin.Context) {
	var bookDTO dto.CreateBookDTO
	// Gunakan DTO untuk binding
	if err := c.ShouldBindJSON(&bookDTO); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Panggil Service
	book, err := ctrl.bookService.Create(bookDTO)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, book)
}

func (ctrl *BookController) GetBooks(c *gin.Context) {
	books, err := ctrl.bookService.FindAll()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, books)
}

func (ctrl *BookController) GetBookByID(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id")) // Error handling disederhanakan

	book, err := ctrl.bookService.FindByID(id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Buku tidak ditemukan"})
		return
	}
	c.JSON(http.StatusOK, book)
}

func (ctrl *BookController) UpdateBook(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))

	var bookDTO dto.UpdateBookDTO
	if err := c.ShouldBindJSON(&bookDTO); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	book, err := ctrl.bookService.Update(id, bookDTO)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, book)
}

func (ctrl *BookController) DeleteBook(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))

	_, err := ctrl.bookService.Delete(id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Buku tidak ditemukan"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "Buku berhasil dihapus"})
}