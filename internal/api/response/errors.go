package response

import (
	"errors"

	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

func IsNotFound(err error) bool {
	return errors.Is(err, mongo.ErrNoDocuments)
}

func IsInvalidObjectID(err error) bool {
	return errors.Is(err, primitive.ErrInvalidHex)
}
