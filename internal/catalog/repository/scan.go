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
	err = s.Scan(&p.ID, &p.Name, &p.Stock, &p.CreatedAt, &p.UpdatedAt)
	if err != nil {
		return model.Product{}, err
	}

	// Ahorita vemos que tipo de fecha utiliza pgs

	return p, nil

}

func scanImage(s scanner) (model.Image, error) {
	var (
		i   model.Image
		err error
	)
	err = s.Scan(&i.ID, &i.ObjectKey, &i.ProductID, &i.Status, &i.CreatedAt, &i.UpdatedAt)
	if err != nil {
		return model.Image{}, nil
	}

	return i, nil
}
