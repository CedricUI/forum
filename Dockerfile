#base
FROM golang:1.25-alpine3.23

RUN mkdir -p /usr/src/app

WORKDIR /usr/src/app

COPY go.mod go.sum ./

RUN go mod download

COPY . .

EXPOSE 8080

ENV HOST=0.0.0.0 PORT=8080

CMD ["go","run","go run cmd/server/main.go"]

