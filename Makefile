docker-restart:
	docker compose down
	docker compose up -d

gqlgen:
	(cd ./app; go run github.com/99designs/gqlgen generate)
