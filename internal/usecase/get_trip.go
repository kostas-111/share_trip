package usecase

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"
)

type TripReader struct {
	repo TripRepository
}

func NewTripReader(repo TripRepository) *TripReader {
	return &TripReader{repo: repo}
}

func (r *TripReader) GetByID(ctx context.Context, id uuid.UUID) (*Trip, error) {
	if id == uuid.Nil {
		return nil, fmt.Errorf("%w: trip_id is required", ErrValidation)
	}

	trip, err := r.repo.GetByID(ctx, id)
	if err != nil {
		if errors.Is(err, ErrTripNotFound) {
			return nil, err
		}
		return nil, fmt.Errorf("TripReader.GetByID: %w", err)
	}

	return trip, nil
}
