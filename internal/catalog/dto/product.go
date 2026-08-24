package dto

import (
	"time"

	"github.com/JesusGCruz/internal/catalog/model"
)

// Requests

// Los unicos datos que no genera el back.
// Junto con validaciones básicas (como que no falte o sea mayor que)
type CreateProduct struct {
	Name  string `json:"name" validate:"required,min=1"`
	Stock int    `json:"stock" validate:"required,min=1"`
}

// El servicio solo entiende de models, entonces lo convertimos.
func (r CreateProduct) ToModel() model.Product {
	return model.Product{
		Name:  r.Name,
		Stock: r.Stock,
	}
}

// Aunque sean los mismos campos de create, no son para lo mismo.
// En este caso sus validaciones son distintas, como que el stock puede ser 0
// (se agotaron las existencias de ese producto), así en caso de cambios no se rompe todo.
type UpdateProduct struct {
	Name  string `json:"name" validate:"required,min=1"`
	Stock int    `json:"stock" validate:"required,min=0"`
}

// Mismo caso de convertir dto a model, pero ahora agregamos el id
// porque así lo necesita el servicio de Update
func (r UpdateProduct) ToModel(id string) model.Product {
	return model.Product{
		ID:    id,
		Name:  r.Name,
		Stock: r.Stock,
	}
}

// Responses

// Estructura basica de un producto como respuesta.
// Aunque sean los mismos que model, este solo funciona como response.
type Product struct {
	ID        string    `json:"product_id"`
	Name      string    `json:"name"`
	Stock     int       `json:"stock"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func FromProduct(p model.Product) Product {
	return Product{
		ID:        p.ID,
		Name:      p.Name,
		Stock:     p.Stock,
		CreatedAt: p.CreatedAt,
		UpdatedAt: p.UpdatedAt,
	}
}

func FromProductAndURL(p model.Product, u string) Product {
	return Product{
		ID:        p.ID,
		Name:      p.Name,
		Stock:     p.Stock,
		CreatedAt: p.CreatedAt,
		UpdatedAt: p.UpdatedAt,
	}
}

// Estructura de la respuesta de un List, no se mandan los productos solos,
// se mantiene una estructura clara (los productos, cuandos se devolvieron y la pagina de donde vienen)
type ProductList struct {
	Products []Product `json:"products"`
	Count    int       `json:"count"`
	Page     int64     `json:"page"`
}

// Como el service solo sabe de models, lo adaptamos a lo que necesitamos.
func FromProducts(ps []model.Product, page int64) ProductList {
	products := make([]Product, 0, len(ps))
	for _, p := range ps {
		products = append(products, FromProduct(p))
	}
	return ProductList{Products: products, Count: len(products), Page: page}
}

func IDsFromProducts(ps []model.Product) []string {
	ids := make([]string, 0, len(ps))
	for _, p := range ps {
		ids = append(ids, p.ID) // arreglar
	}
	return ids
}
