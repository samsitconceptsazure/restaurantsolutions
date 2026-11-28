FROM golang:1.23.6-alpine AS build
WORKDIR /src
COPY . .
RUN go mod tidy && go test ./... && CGO_ENABLED=0 go build -o /api .
FROM alpine:3.21.3
COPY --from=build /api /api
USER 65532:65532
ENTRYPOINT ["/api"]
