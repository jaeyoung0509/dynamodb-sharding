package domain

import "github.com/google/uuid"

type Article struct {
	ID       uuid.UUID
	Owner    User
	Comments []Comment
}
