//go:build integration
// +build integration

package application

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/google/uuid"
	"github.com/jaeyoung0509/go-error-handlings/internal/adapter/dyn"
	"github.com/jaeyoung0509/go-error-handlings/internal/domain"
	"github.com/jaeyoung0509/go-error-handlings/internal/testutil"
)

func BenchmarkGetArticleWithRecentComments(b *testing.B) {
	setupCtx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	_, endpoint := testutil.StartDynamoDBLocal(setupCtx, b)

	cfg, err := config.LoadDefaultConfig(setupCtx,
		config.WithRegion("us-east-1"),
		config.WithCredentialsProvider(credentials.NewStaticCredentialsProvider("test", "test", "")),
		config.WithEndpointResolverWithOptions(aws.EndpointResolverWithOptionsFunc(
			func(service, region string, options ...interface{}) (aws.Endpoint, error) {
				if service == dynamodb.ServiceID {
					return aws.Endpoint{
						URL:               endpoint,
						SigningRegion:     region,
						HostnameImmutable: true,
					}, nil
				}
				return aws.Endpoint{}, &aws.EndpointNotFoundError{}
			},
		)),
	)
	if err != nil {
		b.Fatalf("load config: %v", err)
	}

	ddb := dynamodb.NewFromConfig(cfg)

	cases := []struct {
		name          string
		shardCount    int
		concurrency   int
		totalComments int
		limit         int
	}{
		{
			name:          "single_shard",
			shardCount:    1,
			concurrency:   1,
			totalComments: 1000,
			limit:         50,
		},
		{
			name:          "fanout_sharded",
			shardCount:    10,
			concurrency:   5,
			totalComments: 1000,
			limit:         50,
		},
	}

	for _, tc := range cases {
		b.Run(tc.name, func(b *testing.B) {
			table := fmt.Sprintf("bench_%s_%d", tc.name, time.Now().UnixNano())
			tableCtx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
			testutil.CreateTable(tableCtx, b, ddb, table, "pk", "sk")
			cancel()

			repo := dyn.NewCommentRepo(ddb, table)
			service := NewArticleService(repo)
			service.shardCount = tc.shardCount
			service.concurrency = tc.concurrency

			articleID := uuid.Must(uuid.NewV7())
			authorID := uuid.Must(uuid.NewV7())

			seedComments(context.Background(), b, repo, articleID, authorID, tc.totalComments, tc.shardCount)

			b.ReportAllocs()
			b.ResetTimer()

			for i := 0; i < b.N; i++ {
				if _, err := service.GetArticleWithRecentComments(context.Background(), articleID, tc.limit); err != nil {
					b.Fatalf("get article: %v", err)
				}
			}
		})
	}
}

func seedComments(ctx context.Context, b *testing.B, repo *dyn.CommentRepository, articleID, authorID uuid.UUID, total, shardCount int) {
	b.Helper()

	base := time.Now().Add(-time.Hour).UnixMilli()
	for i := 0; i < total; i++ {
		shard := 0
		if shardCount > 1 {
			shard = i % shardCount
		}
		comment := domain.Comment{
			ID:        uuid.Must(uuid.NewV7()),
			ArticleID: articleID,
			AuthorID:  authorID,
			Body:      "benchmark",
			CreatedAt: base + int64(i),
		}
		if err := repo.Put(ctx, comment, shard); err != nil {
			b.Fatalf("seed comment: %v", err)
		}
	}
}
