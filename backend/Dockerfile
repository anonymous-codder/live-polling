# ---- build stage: compile the Go program ----
FROM golang:1.27 AS build
# go.mod asks for an exact Go patch version; let Go download it if the image is slightly older.
ENV GOTOOLCHAIN=auto
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -o /server ./cmd/server

# ---- run stage: a tiny image with just the program ----
FROM alpine:3
RUN apk add --no-cache ca-certificates && adduser -D app
USER app
COPY --from=build /server /server
ENV GIN_MODE=release
EXPOSE 8080
CMD ["/server"]