FROM golang:alpine AS builder
WORKDIR /app
COPY go.sum go.mod 
RUN go mod download .
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build 

FROM alpine:latest
RUN apk --no-cache add ca-certificates
COPY --from=builder main /
CMD ["./app"]