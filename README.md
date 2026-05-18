# sample-rag-go-pgvector

This is a small Retrieval Augmented Generation API using Go, Postgres pgvector, and OpenAI-compatible HTTP calls.

It has two main endpoints:

- `POST /documents` - split text into chunks, generate embeddings, and store them in Postgres.
- `POST /query` - embed a question, search similar chunks, and generate an answer from the retrieved context.

## Prerequisites

- Go
- Docker
- OpenAI API key
- `jq` for the sample Makefile commands

## Run Locally

Create a local `.env` file:

```bash
cat > .env <<'ENV'
OPENAI_API_KEY=replace-me
OPENAI_EMBEDDING_MODEL=text-embedding-3-small
OPENAI_CHAT_MODEL=gpt-4.1-mini
DATABASE_URL=postgres://rag:rag@localhost:5432/rag?sslmode=disable
HTTP_ADDR=:8080
RAG_CHUNK_WORDS=180
RAG_CHUNK_OVERLAP=30
RAG_TOP_K=4
ENV
```

Update `OPENAI_API_KEY` in `.env`, then start Postgres:

```bash
make db_up
```

Run the API:

```bash
make run
```

Ingest the sample document:

```bash
make ingest
```

Ask a question:

```bash
make query
```

## Architecture

```text
Client
  -> Go API
  -> OpenAI embeddings API
  -> Postgres + pgvector
  -> vector search
  -> OpenAI Responses API
  -> grounded answer
```

## Notes

This sample uses `text-embedding-3-small`, which returns 1536 dimensions by default, so the migration creates `embedding vector(1536)`.

For a production app, you would usually add background ingestion, better chunking, metadata filters, retries, rate-limit handling, and evaluation.
