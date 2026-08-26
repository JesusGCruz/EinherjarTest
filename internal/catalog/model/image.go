// Model es un "Esclavo" de la Base de Datos.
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