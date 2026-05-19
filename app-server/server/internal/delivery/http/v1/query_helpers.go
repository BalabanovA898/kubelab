package v1

import "server/server/internal/domain"

func intToProductCategory(v *int) *domain.ProductCategory {
	if v == nil {
		return nil
	}
	c := domain.ProductCategory(*v)
	return &c
}

func intToReadiness(v *int) *domain.ReadinessForConsuption {
	if v == nil {
		return nil
	}
	r := domain.ReadinessForConsuption(*v)
	return &r
}

func intToDishCategory(v *int) *domain.DishCategory {
	if v == nil {
		return nil
	}
	c := domain.DishCategory(*v)
	return &c
}
