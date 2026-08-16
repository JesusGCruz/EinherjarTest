package dto

import (
	"time"

	"github.com/JesusGCruz/internal/catalog/model"
)

// Requests

type CreateProduct struct {
	Name  string `json:"name" validate:"required,min=1,max=140"`
	Stock int    `json:"stock" validate:"required,min=1"`
}

func (r CreateProduct) ToModel() model.Product {
	return model.Product{
		Name:  r.Name,
		Stock: r.Stock,
	}
}

type UpdateProduct struct {
	Name  string `json:"name" validate:"required,min=1,max=140"`
	Stock int    `json:"stock" validate:"required,min=1"`
	Image Image  `json:"image"`
}

func (r UpdateProduct) ToModel(id string) model.Product {
	return model.Product{
		ID:    id,
		Name:  r.Name,
		Stock: r.Stock,
		Image: r.Image.ToModel(),
	}
}

// Responses

type Product struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	Stock     int       `json:"stock"`
	Image     Image     `json:"image_data"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func FromProduct(p model.Product) Product {
	return Product{
		ID:        p.ID,
		Name:      p.Name,
		Stock:     p.Stock,
		Image:     FromImage(p.Image),
		CreatedAt: p.CreatedAt,
		UpdatedAt: p.UpdatedAt,
	}
}

func FromProductAndURL(p model.Product, u string) Product {
	return Product{
		ID:        p.ID,
		Name:      p.Name,
		Stock:     p.Stock,
		Image:     FromImageAndURL(p.Image, u),
		CreatedAt: p.CreatedAt,
		UpdatedAt: p.UpdatedAt,
	}
}

type ProductList struct {
	Products []Product `json:"products"`
	Count    int       `json:"count"`
	Page     int       `json:"page"`
}

func FromProducts(ps []model.Product) ProductList {
	products := make([]Product, 0, len(ps))
	for _, p := range ps {
		products = append(products, FromProduct(p))
	}
	return ProductList{Products: products, Count: len(products)}
}
func ToProductList(ps []model.Product, urls []string, page int) ProductList {
	products := make([]Product, 0, len(ps))
	for i, p := range ps {
		products = append(products, FromProductAndURL(p, urls[i]))
	}
	return ProductList{Products: products, Count: len(products), Page: page}
}

func IDsFromProducts(ps []model.Product) []string {
	ids := make([]string, 0, len(ps))
	for _, p := range ps {
		ids = append(ids, p.Image.ID)
	}
	return ids
}
