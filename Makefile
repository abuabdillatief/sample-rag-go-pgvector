.PHONY: db_up db_down run tidy ingest query

db_up:
	docker compose up -d

db_down:
	docker compose down

run:
	go run ./cmd/api

tidy:
	go mod tidy

ingest:
	curl -s -X POST http://localhost:8080/documents \
		-H "Content-Type: application/json" \
		-d @docs/sample-request.json | jq

query:
	curl -s -X POST http://localhost:8080/query \
		-H "Content-Type: application/json" \
		-d '{"question":"How does this sample store embeddings?"}' | jq

