package dto

import "time"

type ProductRequest struct {
	Name  string  `json:"name" validate:"required,min=2"`
	Price float64 `json:"price" validate:"gte=0"`
}

type ProductResponse struct {
	ID        int64     `json:"id"`
	Name      string    `json:"name"`
	Price     float64   `json:"price"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}
