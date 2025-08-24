FROM golang:1.23 AS builder

WORKDIR /app

COPY . .

ENV CGO_ENABLED=1

RUN go mod download

RUN go build -o go_final_project .

FROM ubuntu:22.04

WORKDIR /app

COPY --from=builder /app/go_final_project .

COPY web ./web

COPY .env .

ENV TODO_PORT=7540
ENV TODO_DBFILE=scheduler.db
ENV TODO_PASSWORD=12345

EXPOSE 7540

RUN chmod +x go_final_project

CMD ["./go_final_project"]

