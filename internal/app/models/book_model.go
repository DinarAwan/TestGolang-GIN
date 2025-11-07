package models

import "gorm.io/gorm"

// Book struct (Model Entity Database)
type Book struct {
    gorm.Model // Menambahkan ID (uint), CreatedAt, UpdatedAt, DeletedAt
    Title      string `json:"title"`
    Author     string `json:"author"`
}