package dto

import (
	"time"

	"github.com/JesusGCruz/internal/catalog/model"
)

// Image Requests

// Image Responses
type Image struct {
	ID        string    `json:"image_id"`
	ObjectKey string    `json:"object_key"`
	URL       string    `json:"url"`
	Status    string    `json:"status"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func (r Image) ToModel() model.Image {
	return model.Image{
		ID:        r.ID,
		ObjectKey: r.ObjectKey,
		Status:    r.Status,
		CreatedAt: r.CreatedAt,
		UpdatedAt: r.UpdatedAt,
	}
}

func FromImageURL(iu model.ImageURL) Image {
	return Image{
		ID:        iu.Image.ID,
		ObjectKey: iu.Image.ObjectKey,
		URL:       iu.URL,
		Status:    iu.Image.Status,
		CreatedAt: iu.Image.CreatedAt,
		UpdatedAt: iu.Image.UpdatedAt,
	}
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
