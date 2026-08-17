package dto

import (
	"time"

	"github.com/JesusGCruz/internal/catalog/model"
)

// Image Requests
type GetImage struct {
	ID string `json:"image_id" validate:"required"`
}

// Image Responses
type Image struct {
	ID        string    `json:"image_id"`
	URL       string    `json:"image_url"`
	Status    string    `json:"image_status"`
	CreatedAt time.Time `json:"image_created_at"`
}

func (r Image) ToModel() model.Image {
	return model.Image{
		ID:        r.ID,
		Status:    r.Status,
		CreatedAt: r.CreatedAt,
	}
}

type PutImage struct {
	ID        string `json:"image_id"`
	UploadURL string `json:"upload_url"`
	ExpiresIn string `json:"expires_in"`
}

func FromImage(i model.Image) Image {
	return Image{
		ID:        i.ID,
		Status:    i.Status,
		CreatedAt: i.CreatedAt,
	}
}

func FromImageAndURL(i model.Image, url string) Image {
	return Image{
		ID:        i.ID,
		Status:    i.Status,
		URL:       url,
		CreatedAt: i.CreatedAt,
	}
}
