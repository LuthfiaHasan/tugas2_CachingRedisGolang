package model

import "time"

// User adalah struct yang merepresentasikan data pengguna.
type User struct {
	ID        int       `json:"id"`
	Name      string    `json:"name"`
	Email     string    `json:"email"`
	Age       int       `json:"age"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// CreateUserRequest adalah struct untuk validasi body request saat membuat user baru.
// Binding:"required" akan otomatis divalidasi oleh Gin.
type CreateUserRequest struct {
	Name  string `json:"name"  binding:"required,min=2,max=100"`
	Email string `json:"email" binding:"required,email"`
	Age   int    `json:"age"   binding:"required,min=1,max=150"`
}

// UpdateUserRequest adalah struct untuk validasi body request saat update user.
// Semua field opsional (tidak pakai binding:"required").
type UpdateUserRequest struct {
	Name  string `json:"name"  binding:"omitempty,min=2,max=100"`
	Email string `json:"email" binding:"omitempty,email"`
	Age   int    `json:"age"   binding:"omitempty,min=1,max=150"`
}

// APIResponse adalah wrapper standar untuk semua response API.
type APIResponse struct {
	Success bool        `json:"success"`
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
}

// CacheStats menyimpan informasi statistik cache Redis.
type CacheStats struct {
	TotalKeys   int64             `json:"total_keys"`
	UserKeys    []string          `json:"user_keys"`
	KeyDetails  map[string]string `json:"key_details"`
}
