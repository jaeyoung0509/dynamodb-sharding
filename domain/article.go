package domain

import "github.com/google/uuid"

type Article struct {
	ID       uuid.UUID
	Owned    User
	Comments []Comment
}
