package dto

// DTO untuk Create Book (tidak perlu ID)
type CreateBookDTO struct {
    Title  string `json:"title" binding:"required"`
    Author string `json:"author" binding:"required"`
}

// DTO untuk Update Book (binding tidak required, bisa update salah satu)
type UpdateBookDTO struct {
    Title  string `json:"title"`
    Author string `json:"author"`
}