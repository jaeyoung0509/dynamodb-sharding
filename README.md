# Go DDD + Context + Error Handling + DynamoDB Sharding

This repository shows how to combine DDD layering, `context` cancellation, `errgroup` fan-out,
and DynamoDB write sharding + merge reads in a small, focused example.

## What this demonstrates

- DDD-style layers: `domain` -> `application` -> `port` -> `adapter`.
- `context.Context` propagation and cancellation across concurrent work.
- `errgroup.WithContext` for fan-out and fail-fast behavior.
- Error wrapping with `%w` and root-cause preservation via `errors.Join`.
- DynamoDB write sharding + per-shard fan-out queries, merged and sorted by time.

## Project layout

- `internal/domain/`: entities (e.g., `Article`, `Comment`).
- `internal/application/`: usecases (e.g., `ArticleService`).
- `internal/port/`: inbound/outbound interfaces.
- `internal/adapter/dyn/`: DynamoDB implementation of the outbound port.
- `internal/testutil/`: testcontainers helpers and DynamoDB test utilities.

## DynamoDB data model

Single table with a composite key:

- Partition key: `pk` (string)
- Sort key: `sk` (string)

Key format used by the adapter:

- `pk = ARTICLE#<articleID>#SHARD#<n>`
- `sk = TS#<createdAt>#CID#<commentID>`

Item attributes:

- `comment_id`, `article_id`, `author_id` (UUID strings)
- `body` (string)
- `created_at` (number, unix millis)

## Running the example

The main program expects an existing table with `pk`/`sk` keys.

Environment variables:

- `COMMENTS_TABLE` (required)
- `AWS_REGION` (optional, default `us-east-1`)
- `DYNAMODB_ENDPOINT` (optional, for DynamoDB Local)

Example with DynamoDB Local:

```bash
docker run --rm -p 8000:8000 amazon/dynamodb-local
```

Create a table (example using AWS CLI):

```bash
aws dynamodb create-table \
  --table-name comments \
  --attribute-definitions AttributeName=pk,AttributeType=S AttributeName=sk,AttributeType=S \
  --key-schema AttributeName=pk,KeyType=HASH AttributeName=sk,KeyType=RANGE \
  --billing-mode PAY_PER_REQUEST \
  --endpoint-url http://localhost:8000
```

Run:

```bash
export COMMENTS_TABLE=comments
export DYNAMODB_ENDPOINT=http://localhost:8000
go run .
```

## Tests

Unit tests:

```bash
go test ./...
```

Integration tests (requires Docker, fails if Docker is not running):

```bash
go test ./internal/adapter/dyn -tags=integration
```

## Benchmarks

Compare single-shard vs fan-out shard reads (requires Docker):

```bash
go test ./internal/application -tags=integration -bench=BenchmarkGetArticleWithRecentComments -run=^$
```

## Notes

- Fan-out + merge is great for "recent N" reads, but deep pagination needs a different strategy.
- To enforce UUID v7 everywhere, swap `ArticleService`'s `newID` to `uuid.NewV7`.
