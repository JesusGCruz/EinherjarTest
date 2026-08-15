package repository

import "github.com/JesusGCruz/internal/catalog/model"

type scanner interface {
	Scan(dest ...any) error
}

func scanProduct(s scanner) (model.Product, error) {
	var (
		p model.Product
		// createdAt, updatedAt string
		err error
	)
	err = s.Scan(&p.ID, &p.Name, &p.Stock, &p.Image.ID, &p.Image.Status, &p.Image.CreatedAt, 
		&p.CreatedAt, &p.UpdatedAt)
	if err != nil {
		return model.Product{}, err
	}

	// Ahorita vemos que tipo de fecha utiliza pgs

	return p, nil

}
