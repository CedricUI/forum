#base
FROM golang:1.25-alpine3.23

RUN mkdir -p /usr/src/app

WORKDIR /usr/src/app

# Installer gcc pour CGO
RUN apk add --no-cache build-base

COPY go.mod go.sum ./

RUN go mod download

COPY . .

EXPOSE 8080

ENV HOST=0.0.0.0 PORT=8080

# Activer CGO
ENV CGO_ENABLED=1

CMD ["go","run","cmd/server/main.go"]

