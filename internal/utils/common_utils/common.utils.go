package common_utils

import (
	"github.com/google/uuid"
)

func GenerateUUIDV4() string {
	// Generate a UUID v4
	newUUID := uuid.New()
	return newUUID.String()
}
