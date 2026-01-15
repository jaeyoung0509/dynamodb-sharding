package dyn

import (
	"testing"

	"github.com/google/uuid"
	"github.com/jaeyoung0509/go-error-handlings/internal/domain"
)

func TestNewCommentItemKeys(t *testing.T) {
	articleID := uuid.MustParse("11111111-1111-1111-1111-111111111111")
	authorID := uuid.MustParse("22222222-2222-2222-2222-222222222222")
	commentID := uuid.MustParse("33333333-3333-3333-3333-333333333333")

	comment := domain.Comment{
		ID:        commentID,
		ArticleID: articleID,
		AuthorID:  authorID,
		Body:      "hello",
		CreatedAt: 123456789,
	}

	shard := 3
	item := newCommentItem(comment, shard)

	if item.PK != makePartitionKey(articleID, shard) {
		t.Fatalf("pk mismatch: got %q", item.PK)
	}
	if item.SK != makeSortKey(comment.CreatedAt, comment.ID) {
		t.Fatalf("sk mismatch: got %q", item.SK)
	}
	if item.CommentID != comment.ID.String() {
		t.Fatalf("comment_id mismatch: got %q", item.CommentID)
	}
	if item.ArticleID != comment.ArticleID.String() {
		t.Fatalf("article_id mismatch: got %q", item.ArticleID)
	}
	if item.AuthorID != comment.AuthorID.String() {
		t.Fatalf("author_id mismatch: got %q", item.AuthorID)
	}
	if item.Body != comment.Body {
		t.Fatalf("body mismatch: got %q", item.Body)
	}
	if item.CreatedAt != comment.CreatedAt {
		t.Fatalf("created_at mismatch: got %d", item.CreatedAt)
	}
}

func TestCommentItemToDomain(t *testing.T) {
	articleID := uuid.MustParse("aaaaaaaa-aaaa-aaaa-aaaa-aaaaaaaaaaaa")
	authorID := uuid.MustParse("bbbbbbbb-bbbb-bbbb-bbbb-bbbbbbbbbbbb")
	commentID := uuid.MustParse("cccccccc-cccc-cccc-cccc-cccccccccccc")

	tests := []struct {
		name    string
		item    commentItem
		want    domain.Comment
		wantErr bool
	}{
		{
			name: "ok",
			item: commentItem{
				PK:        makePartitionKey(articleID, 1),
				SK:        makeSortKey(10, commentID),
				CommentID: commentID.String(),
				ArticleID: articleID.String(),
				AuthorID:  authorID.String(),
				Body:      "body",
				CreatedAt: 10,
			},
			want: domain.Comment{
				ID:        commentID,
				ArticleID: articleID,
				AuthorID:  authorID,
				Body:      "body",
				CreatedAt: 10,
			},
		},
		{
			name: "bad comment id",
			item: commentItem{
				PK:        makePartitionKey(articleID, 1),
				SK:        makeSortKey(10, commentID),
				CommentID: "not-a-uuid",
				ArticleID: articleID.String(),
				AuthorID:  authorID.String(),
				Body:      "body",
				CreatedAt: 10,
			},
			wantErr: true,
		},
		{
			name: "bad article id",
			item: commentItem{
				PK:        makePartitionKey(articleID, 1),
				SK:        makeSortKey(10, commentID),
				CommentID: commentID.String(),
				ArticleID: "not-a-uuid",
				AuthorID:  authorID.String(),
				Body:      "body",
				CreatedAt: 10,
			},
			wantErr: true,
		},
		{
			name: "bad author id",
			item: commentItem{
				PK:        makePartitionKey(articleID, 1),
				SK:        makeSortKey(10, commentID),
				CommentID: commentID.String(),
				ArticleID: articleID.String(),
				AuthorID:  "not-a-uuid",
				Body:      "body",
				CreatedAt: 10,
			},
			wantErr: true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := tc.item.toDomain()
			if tc.wantErr {
				if err == nil {
					t.Fatal("expected error, got nil")
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tc.want {
				t.Fatalf("unexpected domain comment: %#v", got)
			}
		})
	}
}
