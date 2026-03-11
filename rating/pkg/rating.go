// Package model
package model

type (
	RecordID   string
	RecordType string
)

type (
	UserID      string
	RatingValue int
)

const RecordTypeMovie = RecordType("movie")

type Rating struct {
	RecordID   string      `json:"recordId"`
	RecordType string      `json:"recordType"`
	UserID     UserID      `json:"userId"`
	Value      RatingValue `json:"value"`
}
