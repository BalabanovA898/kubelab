package usecase

import "errors"

const MaxPhotos = 5

var ErrTooManyPhotos = errors.New("photos count must be at most 5")

func validatePhotosCount(count int) error {
	if count > MaxPhotos {
		return ErrTooManyPhotos
	}
	return nil
}
