FROM golang:1-alpine AS build
WORKDIR /src

COPY go.mod go.sum ./
RUN go mod download

COPY cmd ./cmd
COPY internal ./internal

RUN CGO_ENABLED=0 GOOS=linux go build -o /out/berseri-web ./cmd/web
RUN CGO_ENABLED=0 GOOS=linux go build -o /out/berseri-seed ./cmd/seed

FROM alpine:3.20

RUN apk add --no-cache tzdata ca-certificates && \
    addgroup -S berseri && adduser -S -G berseri berseri

WORKDIR /app

COPY --from=build /out/berseri-web ./berseri-web
COPY --from=build /out/berseri-seed ./berseri-seed
COPY templates ./templates
COPY static ./static

USER berseri

EXPOSE 8080

ENTRYPOINT ["./berseri-web"]
