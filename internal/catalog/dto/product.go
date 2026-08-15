package dto

import (
	"time"

	"github.com/JesusGCruz/internal/catalog/model"
)

// Requests

type CreateProduct struct {
	Name  string `json:"name" validate:"required,min=1,max=140"`
	Stock int    `json:"stock" validate:"required,min=1"`
	Image string `json:"image"`
}

func (r CreateProduct) ToModel() model.Product {
	return model.Product{
		Name:  r.Name,
		Stock: r.Stock,
		Image: r.Image,
	}
}

type UpdateProduct struct {
	Name  string `json:"name" validate:"required,min=1,max=140"`
	Stock int    `json:"stock" validate:"required,min=1"`
	Image string `json:"image"`
}

func (r UpdateProduct) ToModel(id string) model.Product {
	return model.Product{
		ID:    id,
		Name:  r.Name,
		Stock: r.Stock,
		Image: r.Image,
	}
}

// Responses

type Product struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	Stock     int       `json:"stock"`
	Image     string    `json:"image"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func FromProduct(p model.Product) Product {
	return Product{
		ID:        p.ID,
		Name:      p.Name,
		Stock:     p.Stock,
		Image:     p.Image,
		CreatedAt: p.CreatedAt,
		UpdatedAt: p.UpdatedAt,
	}
}

type ProductList struct {
	Products []Product `json:"products"`
	Count    int       `json:"count"`
}

func FromProducts(ps []model.Product) ProductList {
	products := make([]Product, 0, len(ps))
	for _, p := range ps {
		products = append(products, FromProduct(p))
	}
	return ProductList{Products: products, Count: len(products)}
}
