package model

import "time"

// En model es la representación de la tabla de la db.
// Sin etiquetas json porque model es lo minimo y no sabe de nada ni de nadie.
type Product struct {
	ID        string
	Name      string
	Stock     int
	Image     string
	CreatedAt time.Time
	UpdatedAt time.Time
}
