FROM golang:1.25-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -o /out/api ./cmd/api \
 && CGO_ENABLED=0 go build -o /out/createadmin ./cmd/createadmin \
 && CGO_ENABLED=0 go build -o /out/seed ./cmd/seed

FROM build AS test
CMD ["go", "test", "-count=1", "./tests/..."]

FROM alpine:3.21
RUN adduser -D -u 10001 app
COPY --from=build /out/ /usr/local/bin/
USER app
EXPOSE 8080
HEALTHCHECK --interval=10s --timeout=3s --retries=5 \
  CMD wget -qO- http://127.0.0.1:8080/api/health/ || exit 1
CMD ["api"]
