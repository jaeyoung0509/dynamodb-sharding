package domain

import (
	"errors"

	"github.com/google/uuid"
)

var ErrorUserNotFound = errors.New("user not found")

type User struct {
	ID   uuid.UUID
	name string
}
