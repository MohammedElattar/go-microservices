// Package grpc
package grpc

import (
	"context"
	"errors"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"movieexample.com/metadata/cmd/gen"
	"movieexample.com/rating/internal/controller"
	model "movieexample.com/rating/pkg"
)

type Handler struct {
	gen.UnimplementedRatingServiceServer
	svc *controller.Controller
}

func New(ctrl *controller.Controller) *Handler {
	return &Handler{svc: ctrl}
}

func (h *Handler) GetAggregatedRating(ctx context.Context, req *gen.GetAggregatedRatingRequest) (*gen.GetAggregatedRatingResponse, error) {
	if req == nil || req.GetRecordId() == "" || req.GetRecordType() == "" {
		return nil, status.Errorf(codes.InvalidArgument, "nil req or record id is not valid or either record type is not valid")
	}

	v, err := h.svc.GetAggregatedRating(ctx, model.RecordID(req.GetRecordId()), model.RecordType(req.GetRecordType()))

	if err != nil && errors.Is(err, controller.ErrNotFound) {
		return nil, status.Errorf(codes.NotFound, err.Error())
	} else if err != nil {
		return nil, status.Errorf(codes.Internal, err.Error())
	}

	return &gen.GetAggregatedRatingResponse{RatingValue: v}, nil
}

func (h *Handler) PutRating(ctx context.Context, req *gen.PutRatingRequest) (*gen.PutRatingResponse, error) {
	if req == nil || req.GetUserId() == "" || req.GetRecordId() == "" || req.GetRecordType() == "" {
		return nil, status.Errorf(codes.InvalidArgument, "nil req or record id is not valid or either record type is not valid")
	}

	err := h.svc.PutRating(
		ctx,
		model.RecordID(req.GetRecordId()),
		model.RecordType(req.GetRecordType()),
		model.UserID(req.GetUserId()),
		model.RatingValue(req.GetRatingValue()),
	)
	if err != nil {
		return nil, status.Errorf(codes.Internal, err.Error())
	}

	return &gen.PutRatingResponse{}, nil
}
