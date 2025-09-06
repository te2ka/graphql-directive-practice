FROM golang:1.25-alpine

WORKDIR /app

RUN go install github.com/air-verse/air@latest

COPY ./app/go.mod ./app/go.sum ./
RUN go mod download

CMD ["air", "-c", ".air.toml"]
