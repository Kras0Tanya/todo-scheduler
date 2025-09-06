FROM golang:1.24.2 AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o todo-scheduler main.go

FROM ubuntu:latest

WORKDIR /app

COPY --from=builder /app/todo-scheduler /app/todo-scheduler

COPY web /app/web

EXPOSE 7540

ENV TODO_PORT=7540
ENV TODO_DBFILE=/app/scheduler.db
ENV TODO_PASSWORD=qwerty12345

CMD ["./todo-scheduler"]