package database

import (
	"fmt"
	"os" // Untuk membaca environment variables

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

var DB *gorm.DB // Variabel global untuk menampung koneksi DB

// ConnectDB menginisialisasi koneksi ke database
func ConnectDB() {
	var err error
	
	// Ambil konfigurasi dari Environment Variables
	user := os.Getenv("DB_USER")
	password := os.Getenv("DB_PASSWORD")
	host := os.Getenv("DB_HOST")
	port := os.Getenv("DB_PORT")
	dbname := os.Getenv("DB_NAME")

	// Data Source Name (DSN) untuk MySQL
	// "user:pass@tcp(127.0.0.1:3306)/dbname?charset=utf8mb4&parseTime=True&loc=Local"
	dsn := fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?charset=utf8mb4&parseTime=True&loc=Local",
		user, password, host, port, dbname)

	// Buka koneksi
	DB, err = gorm.Open(mysql.Open(dsn), &gorm.Config{})

	if err != nil {
		panic("Gagal terhubung ke database!")
	}

	fmt.Println("Koneksi database berhasil.")
}