package dyn

import (
	"context"
	"fmt"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/feature/dynamodb/attributevalue"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"
	"github.com/google/uuid"
	"github.com/jaeyoung0509/go-error-handlings/internal/domain"
	"github.com/jaeyoung0509/go-error-handlings/internal/port/outbound"
)

const (
	attrPK        = "pk"
	attrSK        = "sk"
	attrCommentID = "comment_id"
	attrArticleID = "article_id"
	attrAuthorID  = "author_id"
	attrBody      = "body"
	attrCreatedAt = "created_at"
)

type commentItem struct {
	PK        string `dynamodbav:"pk"`
	SK        string `dynamodbav:"sk"`
	CommentID string `dynamodbav:"comment_id"`
	ArticleID string `dynamodbav:"article_id"`
	AuthorID  string `dynamodbav:"author_id"`
	Body      string `dynamodbav:"body"`
	CreatedAt int64  `dynamodbav:"created_at"`
}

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

func (r *CommentRepository) ListRecentArticleByShard(ctx context.Context, articleID uuid.UUID, shard int, limit int) ([]domain.Comment, error) {
	if limit <= 0 {
		return []domain.Comment{}, nil
	}

	pk := makePartitionKey(articleID, shard)
	out, err := r.ddb.Query(ctx, &dynamodb.QueryInput{
		TableName:              aws.String(r.table),
		KeyConditionExpression: aws.String("#pk = :pk"),
		ExpressionAttributeNames: map[string]string{
			"#pk": attrPK,
		},
		ExpressionAttributeValues: map[string]types.AttributeValue{
			":pk": &types.AttributeValueMemberS{Value: pk},
		},
		Limit:            aws.Int32(int32(limit)),
		ScanIndexForward: aws.Bool(false),
	})
	if err != nil {
		return nil, fmt.Errorf("query comments: %w", err)
	}

	var items []commentItem
	if err := attributevalue.UnmarshalListOfMaps(out.Items, &items); err != nil {
		return nil, fmt.Errorf("unmarshal comments: %w", err)
	}

	comments := make([]domain.Comment, 0, len(items))
	for _, item := range items {
		c, err := item.toDomain()
		if err != nil {
			return nil, fmt.Errorf("parse comment item: %w", err)
		}
		comments = append(comments, c)
	}
	return comments, nil
}

func (r *CommentRepository) Put(ctx context.Context, c domain.Comment, shard int) error {
	dto := newCommentItem(c, shard)
	item, err := attributevalue.MarshalMap(dto)
	if err != nil {
		return fmt.Errorf("marshal comment: %w", err)
	}

	_, err = r.ddb.PutItem(ctx, &dynamodb.PutItemInput{
		TableName: aws.String(r.table),
		Item:      item,
	})
	if err != nil {
		return fmt.Errorf("put comment: %w", err)
	}
	return nil
}

func makePartitionKey(articleID uuid.UUID, shard int) string {
	return fmt.Sprintf("ARTICLE#%s#SHARD#%d", articleID, shard)
}

func makeSortKey(createdAt int64, commentID uuid.UUID) string {
	return fmt.Sprintf("TS#%013d#CID#%s", createdAt, commentID)
}

func newCommentItem(c domain.Comment, shard int) commentItem {
	return commentItem{
		PK:        makePartitionKey(c.ArticleID, shard),
		SK:        makeSortKey(c.CreatedAt, c.ID),
		CommentID: c.ID.String(),
		ArticleID: c.ArticleID.String(),
		AuthorID:  c.AuthorID.String(),
		Body:      c.Body,
		CreatedAt: c.CreatedAt,
	}
}

func (i commentItem) toDomain() (domain.Comment, error) {
	id, err := uuid.Parse(i.CommentID)
	if err != nil {
		return domain.Comment{}, fmt.Errorf("parse comment_id: %w", err)
	}
	articleID, err := uuid.Parse(i.ArticleID)
	if err != nil {
		return domain.Comment{}, fmt.Errorf("parse article_id: %w", err)
	}
	authorID, err := uuid.Parse(i.AuthorID)
	if err != nil {
		return domain.Comment{}, fmt.Errorf("parse author_id: %w", err)
	}

	return domain.Comment{
		ID:        id,
		ArticleID: articleID,
		AuthorID:  authorID,
		Body:      i.Body,
		CreatedAt: i.CreatedAt,
	}, nil
}
