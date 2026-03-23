FROM golang:1.25.6-alpine AS builder

WORKDIR /app

COPY ["go.mod", "go.sum", "./"]

RUN go mod download

COPY . . 

RUN CGO_ENABLED=0 GOOS=linux go build -o /main ./cmd/app/main.go

FROM alpine AS runner

COPY --from=builder /main /
COPY ./config.yaml /config.yaml

CMD ["/main"]
