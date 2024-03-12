FROM golang:1.20-alpine as builder

RUN apk update && apk add --no-cache make

WORKDIR /usr/src
COPY go.mod .
COPY go.sum .

RUN go mod download
COPY . .

RUN CGO_ENABLED=0 GOOS=linux make build

FROM alpine:latest

EXPOSE 60 60
WORKDIR /app

COPY --from=builder /usr/src/build/main .
COPY --from=builder /usr/src/config.yaml .

# CMD ["/app/main", "--config", "/app/config.yaml"]

CMD ["ls -la"]