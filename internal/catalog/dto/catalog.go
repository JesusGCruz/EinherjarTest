package dto

import (
	"time"

	"github.com/JesusGCruz/internal/catalog/model"
)

type ProductDetails struct {
	ID         string      `json:"product_id"`
	Name       string      `json:"name"`
	Stock      int         `json:"stock"`
	CreatedAt  time.Time   `json:"created_at"`
	UpdatedAt  time.Time   `json:"updated_at"`
	ImagesInfo []ImageInfo `json:"images_info"`
}

type ImageInfo struct {
	ID      string `json:"image_id"`
	URL     string `json:"image_url"`
	Expires string `json:"expires"`
}

type ImageDetails struct {
	ID        string    `json:"image_id"`
	ObjectKey string    `json:"object_key"`
	ProductID string    `json:"product_id"`
	Status    string    `json:"status"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
	URL       string    `json:"url"`
	Expires   string    `json:"expires"`
}

func FromImageAndURL(i model.Image, url, expires string) ImageDetails {
	return ImageDetails{
		ID:        i.ID,
		ObjectKey: i.ObjectKey,
		ProductID: i.ProductID,
		Status:    i.Status,
		CreatedAt: i.CreatedAt,
		UpdatedAt: i.UpdatedAt,
		URL:       url,
		Expires:   expires,
	}
}
