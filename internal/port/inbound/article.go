package inbound

import (
	"context"

	"github.com/google/uuid"
	"github.com/jaeyoung0509/go-error-handlings/internal/domain"
)

type ArticleUsecase interface {
	GetArticleWithRecentComments(ctx context.Context, articleID uuid.UUID, limit int) (domain.Article, error)
	AddComment(ctx context.Context, articleID uuid.UUID, authorID uuid.UUID, body string) (domain.Comment, error)
}
