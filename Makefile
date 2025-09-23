docker-restart:
	docker compose down
	docker compose up -d

gqlgen:
	(cd ./app; go tool gqlgen generate)
