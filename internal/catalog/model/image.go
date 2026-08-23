package model

import "time"

type Image struct {
	ID        string
	ObjectKey string
	ProductID string
	Status    string
	CreatedAt time.Time
	UpdatedAt time.Time
}
