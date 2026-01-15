//go:build integration
// +build integration

package dyn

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
	"github.com/jaeyoung0509/go-error-handlings/internal/domain"
	"github.com/jaeyoung0509/go-error-handlings/internal/testutil"
)

func TestCommentRepository_ListRecentArticleByShard(t *testing.T) {
	testutil.RequireDocker(t)

	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	_, endpoint := testutil.StartDynamoDBLocal(ctx, t)

	cfg, err := config.LoadDefaultConfig(ctx,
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
		t.Fatalf("load config: %v", err)
	}

	ddb := dynamodb.NewFromConfig(cfg)
	table := fmt.Sprintf("comments_%d", time.Now().UnixNano())
	testutil.CreateTable(ctx, t, ddb, table, attrPK, attrSK)

	repo := NewCommentRepo(ddb, table)
	articleID := uuid.MustParse("aaaaaaaa-aaaa-aaaa-aaaa-aaaaaaaaaaaa")
	authorID := uuid.MustParse("bbbbbbbb-bbbb-bbbb-bbbb-bbbbbbbbbbbb")
	shard := 2

	comments := []domain.Comment{
		{
			ID:        uuid.MustParse("11111111-1111-1111-1111-111111111111"),
			ArticleID: articleID,
			AuthorID:  authorID,
			Body:      "first",
			CreatedAt: 1000,
		},
		{
			ID:        uuid.MustParse("22222222-2222-2222-2222-222222222222"),
			ArticleID: articleID,
			AuthorID:  authorID,
			Body:      "second",
			CreatedAt: 2000,
		},
	}

	for _, c := range comments {
		if err := repo.Put(ctx, c, shard); err != nil {
			t.Fatalf("put comment: %v", err)
		}
	}

	tests := []struct {
		name    string
		limit   int
		wantIDs []uuid.UUID
	}{
		{
			name:    "limit one",
			limit:   1,
			wantIDs: []uuid.UUID{comments[1].ID},
		},
		{
			name:    "limit two",
			limit:   2,
			wantIDs: []uuid.UUID{comments[1].ID, comments[0].ID},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := repo.ListRecentArticleByShard(ctx, articleID, shard, tc.limit)
			if err != nil {
				t.Fatalf("list comments: %v", err)
			}
			if len(got) != len(tc.wantIDs) {
				t.Fatalf("unexpected comment count: got %d want %d", len(got), len(tc.wantIDs))
			}
			for i, wantID := range tc.wantIDs {
				if got[i].ID != wantID {
					t.Fatalf("unexpected id at %d: got %s want %s", i, got[i].ID, wantID)
				}
			}
		})
	}
}
