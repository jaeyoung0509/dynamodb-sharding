package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/google/uuid"
	"github.com/jaeyoung0509/go-error-handlings/internal/adapter/dyn"
	"github.com/jaeyoung0509/go-error-handlings/internal/application"
	"github.com/jaeyoung0509/go-error-handlings/internal/port/inbound"
	"github.com/jaeyoung0509/go-error-handlings/internal/port/outbound"
)

func main() {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	table := os.Getenv("COMMENTS_TABLE")
	if table == "" {
		log.Fatal("COMMENTS_TABLE is required")
	}

	region := os.Getenv("AWS_REGION")
	if region == "" {
		region = "us-east-1"
	}

	cfgOpts := []func(*config.LoadOptions) error{
		config.WithRegion(region),
	}

	endpoint := os.Getenv("DYNAMODB_ENDPOINT")
	if endpoint != "" {
		cfgOpts = append(cfgOpts,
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
	}

	cfg, err := config.LoadDefaultConfig(ctx, cfgOpts...)
	if err != nil {
		log.Fatalf("load aws config: %v", err)
	}

	ddb := dynamodb.NewFromConfig(cfg)
	var repo outbound.CommentRepository = dyn.NewCommentRepo(ddb, table)
	var usecase inbound.ArticleUsecase = application.NewArticleService(repo)

	articleID := uuid.Must(uuid.NewV7())
	authorID := uuid.Must(uuid.NewV7())

	if _, err := usecase.AddComment(ctx, articleID, authorID, "first comment"); err != nil {
		log.Fatalf("add comment: %v", err)
	}
	if _, err := usecase.AddComment(ctx, articleID, authorID, "second comment"); err != nil {
		log.Fatalf("add comment: %v", err)
	}

	article, err := usecase.GetArticleWithRecentComments(ctx, articleID, 5)
	if err != nil {
		log.Fatalf("get article: %v", err)
	}

	fmt.Printf("article=%s comments=%d\n", article.ID, len(article.Comments))
	for _, comment := range article.Comments {
		fmt.Printf("- %s\n", comment.Body)
	}
}
