package dyn

import (
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/jaeyoung0509/go-error-handlings/port/outbound"
)

type CommentRepository struct {
	ddb   *dynamodb.Client
	table string
}

func NewCommentRepo(ddb *dynamodb.Client, table string) *CommentRepository {
	return &CommentRepository{
		ddb:   ddb,
		table: table,
	}
}

var _ outbound.CommentRepository = (*CommentRepository)(nil)

func (r *CommentRepository) CreateComment(comment *outbound.Comment) error {
	// Implementation here
	return nil
}
