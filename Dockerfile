FROM golang:1.24-alpine AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux go build -o /todo-app ./main.go

FROM alpine:latest

RUN apk --no-cache add ca-certificates

COPY --from=builder /todo-app /usr/local/bin/todo-app

COPY --from=builder /app/web /web

EXPOSE 7540

CMD ["todo-app"]