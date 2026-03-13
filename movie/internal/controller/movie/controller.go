// Package movie
package movie

import (
	"context"
	"errors"
	"log"

	metadataModel "movieexample.com/metadata/pkg"
	"movieexample.com/movie/internal/gateway"
	movieModel "movieexample.com/movie/pkg"
	model "movieexample.com/rating/pkg"
)

var ErrNotFound = errors.New("movie metadata not found")

type ratingGateway interface {
	GetAggregatedRating(ctx context.Context, recordID model.RecordID, recordType model.RecordType) (float64, error)
	PutRating(ctx context.Context, recordID model.RecordID, recordType model.RecordType, rating *model.Rating) error
}

type metadataGateway interface {
	Get(ctx context.Context, id string) (*metadataModel.Metadata, error)
}

type Controller struct {
	ratingGateway   ratingGateway
	metadataGateway metadataGateway
}

func New(metadataGateway metadataGateway, ratingGateway ratingGateway) *Controller {
	return &Controller{
		ratingGateway:   ratingGateway,
		metadataGateway: metadataGateway,
	}
}

func (ctrl *Controller) Get(ctx context.Context, id string) (*movieModel.MovieDetails, error) {
	metadata, err := ctrl.metadataGateway.Get(ctx, id)

	log.Println("Metadata is fount !", err)
	if err != nil && errors.Is(err, gateway.ErrNotFound) {
		return nil, ErrNotFound
	} else if err != nil {
		return nil, err
	}
	details := &movieModel.MovieDetails{Metadata: *metadata}
	rating, err := ctrl.ratingGateway.GetAggregatedRating(ctx, model.
		RecordID(id), model.RecordTypeMovie)
	if err != nil && !errors.Is(err, gateway.ErrNotFound) {
		// Just proceed in this case, it's ok not to have ratings yet.
	} else if err != nil {
		return nil, err
	} else {
		details.Rating = &rating
	}

	return details, nil
}
