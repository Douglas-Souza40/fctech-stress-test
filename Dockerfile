# Build stage
FROM golang:1.24-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o /bin/stresstest ./cmd/cli

# Final image
FROM alpine:3.18
RUN apk add --no-cache ca-certificates
COPY --from=build /bin/stresstest /bin/stresstest
ENTRYPOINT ["/bin/stresstest"]
