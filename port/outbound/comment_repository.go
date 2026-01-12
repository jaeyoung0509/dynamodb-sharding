package outbound

import (
	"context"

	"github.com/google/uuid"
	"github.com/jaeyoung0509/go-error-handlings/domain"
)

type CommentRepository interface {
	ListRecentArticleShared(ctx context.Context, articleID uuid.UUID, shard int, limit int) ([]domain.Comment, error)

	Put(ctx context.Context, c domain.Comment, shared int) error
}
