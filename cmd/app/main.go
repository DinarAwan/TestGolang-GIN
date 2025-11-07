package main

import (
	// Impor semua package yang kita buat
	"gin-api/internal/app/controllers"
	"gin-api/internal/app/models"
	"gin-api/internal/app/repositories"
	"gin-api/internal/app/routes"
	"gin-api/internal/app/services"
	"gin-api/internal/database" // Sesuaikan
	"log"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func main() {
	// 1. Load .env file
	err := godotenv.Load()
	if err != nil {
		log.Fatal("Error loading .env file")
	}

	// 2. Inisialisasi Database
	database.ConnectDB()
	db := database.DB // Ambil koneksi DB

	// 3. Jalankan AutoMigrate (dari GORM)
	// Ini akan membuat tabel 'books' jika belum ada
	db.AutoMigrate(&models.Book{})

	// 4. Inisialisasi semua lapisan (Dependency Injection manual)
	// Urutan: Repository -> Service -> Controller
	bookRepository := repositories.NewBookRepository(db)
	bookService := services.NewBookService(bookRepository)
	bookController := controllers.NewBookController(bookService)

	// 5. Setup Gin Router
	router := gin.Default()

	// 6. Setup Rute (passing controller)
	routes.SetupRouter(router, bookController)

	// 7. Jalankan Server
	log.Println("Server berjalan di http://localhost:8080")
	router.Run(":8080")
}