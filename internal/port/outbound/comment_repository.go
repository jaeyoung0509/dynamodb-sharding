package outbound

import (
	"context"

	"github.com/google/uuid"
	"github.com/jaeyoung0509/go-error-handlings/internal/domain"
)

type CommentRepository interface {
	ListRecentArticleByShard(ctx context.Context, articleID uuid.UUID, shard int, limit int) ([]domain.Comment, error)

	Put(ctx context.Context, c domain.Comment, shard int) error
}
