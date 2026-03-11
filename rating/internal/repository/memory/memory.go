// Package memory
package memory

import (
	"context"

	"movieexample.com/rating/internal/repository"
	model "movieexample.com/rating/pkg"
)

type Repository struct {
	data map[model.RecordType]map[model.RecordID][]model.Rating
}

func New() *Repository {
	return &Repository{
		data: map[model.RecordType]map[model.RecordID][]model.Rating{},
	}
}

func (r *Repository) Get(ctx context.Context, recordID model.RecordID, recordType model.RecordType) ([]model.Rating, error) {
	_, ok := r.data[recordType]

	if !ok {
		return nil, repository.ErrNotFound
	}

	v, ok := r.data[recordType][recordID]

	if !ok {
		return nil, repository.ErrNotFound
	}

	return v, nil
}

func (r *Repository) Put(ctx context.Context, recordID model.RecordID, recordType model.RecordType, userID model.UserID, value model.RatingValue) error {
	if _, ok := r.data[recordType]; !ok {
		r.data[recordType] = map[model.RecordID][]model.Rating{}
	}

	rating := model.Rating{
		RecordType: string(recordType),
		RecordID:   string(recordID),
		UserID:     userID,
		Value:      value,
	}

	r.data[recordType][recordID] = append(r.data[recordType][recordID], rating)

	return nil
}

/*

{movie: {
1: [{value: 5}, {}]
}}
*/
