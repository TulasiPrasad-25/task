FROM golang:1.23-alpine AS build

WORKDIR /app
COPY go.mod go.sum* ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o /user-age-api ./cmd/server

FROM alpine:3.20

WORKDIR /app
COPY --from=build /user-age-api /usr/local/bin/user-age-api
EXPOSE 8080
CMD ["user-age-api"]
