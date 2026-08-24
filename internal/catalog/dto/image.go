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
	ID        string `json:"image_id"`
	ObjectKey string `json:"object_key"`
	// Pensar/Preguntar como conectar la db con minio
	// guardar al mismo tiempo pues, para
	URL       string    `json:"url"`
	Status    string    `json:"status"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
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
		ObjectKey: i.ObjectKey,
		Status:    i.Status,
		CreatedAt: i.CreatedAt,
		UpdatedAt: i.UpdatedAt,
	}
}

func FromImageAndURL(i model.Image, url string) Image {
	return Image{
		ID:        i.ID,
		ObjectKey: i.ObjectKey,
		Status:    i.Status,
		URL:       url,
		CreatedAt: i.CreatedAt,
		UpdatedAt: i.UpdatedAt,
	}
}
