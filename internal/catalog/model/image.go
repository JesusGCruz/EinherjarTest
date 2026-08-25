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

// Preguntar que puedo hacer o donde va el campo de URL,
// ya que no es propio de la db.
type ImageURL struct {
	Image Image
	URL   string
}
