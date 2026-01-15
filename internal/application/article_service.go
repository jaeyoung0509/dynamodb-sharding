package application

import (
	"context"
	"errors"
	"fmt"
	"hash/fnv"
	"sort"
	"time"

	"github.com/google/uuid"
	"github.com/jaeyoung0509/go-error-handlings/internal/domain"
	"github.com/jaeyoung0509/go-error-handlings/internal/port/inbound"
	"github.com/jaeyoung0509/go-error-handlings/internal/port/outbound"
	"golang.org/x/sync/errgroup"
)

var (
	ErrCommentsUnavailable = errors.New("comments are unavailable")
)

type ArticleService struct {
	comments    outbound.CommentRepository
	shardCount  int
	concurrency int
	now         func() time.Time
	newID       func() uuid.UUID
}

func NewArticleService(comments outbound.CommentRepository) *ArticleService {
	return &ArticleService{
		comments:    comments,
		shardCount:  10,
		concurrency: 5,
		now:         time.Now,
		newID:       uuid.New,
	}
}

var _ inbound.ArticleUsecase = (*ArticleService)(nil)

func (s *ArticleService) GetArticleWithRecentComments(ctx context.Context, articleID uuid.UUID, limit int) (domain.Article, error) {

	article := domain.Article{ID: articleID}

	perShard := limit / s.shardCount
	if perShard < 1 {
		perShard = 1
	}

	g, gctx := errgroup.WithContext(ctx)
	g.SetLimit(s.concurrency)

	type part struct{ cs []domain.Comment }
	ch := make(chan part, s.shardCount)

	for shard := 0; shard < s.shardCount; shard++ {
		shard := shard
		g.Go(func() error {
			cs, err := s.comments.ListRecentArticleByShard(gctx, articleID, shard, perShard)
			if err != nil {
				return fmt.Errorf("load comments shard=%d , %w", shard, err)
			}
			select {
			case ch <- part{cs: cs}:
				return nil
			case <-gctx.Done():
				return gctx.Err()
			}
		})
	}

	if err := g.Wait(); err != nil {
		close(ch)
		return domain.Article{}, errors.Join(ErrCommentsUnavailable, err)
	}
	close(ch)

	var merged []domain.Comment
	for p := range ch {
		merged = append(merged, p.cs...)
	}

	sort.Slice(merged, func(i, j int) bool {
		return merged[i].CreatedAt > merged[j].CreatedAt
	})
	if len(merged) > limit {
		merged = merged[:limit]
	}

	article.Comments = merged
	return article, nil

}

func (s *ArticleService) AddComment(ctx context.Context, articleID, authorID uuid.UUID, body string) (domain.Comment, error) {
	c := domain.Comment{
		ID:        s.newID(),
		ArticleID: articleID,
		AuthorID:  authorID,
		Body:      body,
		CreatedAt: s.now().UnixMilli(),
	}

	shard := shardForUser(authorID, s.shardCount)
	if err := s.comments.Put(ctx, c, shard); err != nil {
		return domain.Comment{}, fmt.Errorf("put comment: %w", err)
	}
	return c, nil
}

func shardForUser(userID uuid.UUID, shardCount int) int {
	h := fnv.New32a()
	_, _ = h.Write([]byte(userID.String()))
	return int(h.Sum32()) % shardCount
}
