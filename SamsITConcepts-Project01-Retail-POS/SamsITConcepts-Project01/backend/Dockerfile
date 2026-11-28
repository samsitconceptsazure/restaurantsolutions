FROM golang:1.23.12-alpine AS build
WORKDIR /src
COPY . .
RUN CGO_ENABLED=0 go build -o /pos .
FROM alpine:3.22
COPY --from=build /pos /pos
USER 65532:65532
EXPOSE 8080
ENTRYPOINT ["/pos"]
