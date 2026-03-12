# syntax=docker/dockerfile:1

FROM golang:1.22-alpine AS builder

WORKDIR /app

RUN apk add --no-cache ca-certificates git

# copia o go.mod primeiro
COPY go.mod ./

# copia o restante do projeto
COPY . .

# gera/atualiza dependências dentro do container
RUN go mod tidy

# baixa módulos
RUN go mod download

# roda testes
RUN go test ./...

# gera binário
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -ldflags="-s -w" -o /app/server ./cmd/server


FROM alpine:3.20

WORKDIR /app

RUN apk add --no-cache ca-certificates && \
    addgroup -S app && adduser -S app -G app

COPY --from=builder /app/server /app/server

ENV HTTP_PORT=8080

EXPOSE 8080

USER app

CMD ["/app/server"]