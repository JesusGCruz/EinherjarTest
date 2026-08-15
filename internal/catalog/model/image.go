package model

import "time"

type Image struct {
	ID        string
	Status    string
	CreatedAt time.Time
}
