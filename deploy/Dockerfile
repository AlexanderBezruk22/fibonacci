FROM golang:1.25-alpine

ARG UID
ARG GID

RUN addgroup -g 1000 fibonacci && adduser -D -u 1000 -G fibonacci fibonacci

USER fibonacci

WORKDIR /app

COPY --chown=fibonacci:fibonacci ../go.mod ../go.sum ./

RUN go install github.com/air-verse/air@v1.61.7



RUN go mod download

CMD ["air", "-c", ".air.toml"]
