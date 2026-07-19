package utils

import (
	"github.com/google/uuid"
)

func GenerateUUIDV7() (uuid.UUID, error) {
	buildId, err := uuid.NewV7()

	return buildId, err
}
