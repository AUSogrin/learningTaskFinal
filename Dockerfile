 
FROM golang:1.23.0 AS builder

WORKDIR /app
COPY . .


RUN GOOS=linux GOARCH=amd64 go build -o scheduler .


FROM ubuntu:latest


RUN apt-get update && apt-get install -y \
    ca-certificates \
    && rm -rf /var/lib/apt/lists/*

WORKDIR /app


COPY --from=builder /app/scheduler .
COPY web ./web/


ENV TODO_PORT=7540 \
    TODO_DBFILE=/data/scheduler.db \
    TODO_PASSWORD=

EXPOSE 7540
VOLUME /data

CMD ["./scheduler"]