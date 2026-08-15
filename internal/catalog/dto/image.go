package dto

import (
	"time"

	"github.com/JesusGCruz/internal/catalog/model"
)

type Image struct {
	ID        string    `json:"image_id"`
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

func FromImage(i model.Image) Image {
	return Image{
		ID:        i.ID,
		Status:    i.Status,
		CreatedAt: i.CreatedAt,
	}
}
