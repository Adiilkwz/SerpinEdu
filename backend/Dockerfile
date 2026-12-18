# Image of the API application and the worker (DIP-29). Both programs are built from one code
# base (ADR-0008) into one image; Docker Compose starts each of them with its own command.

# --- Build ---
# The Go version follows backend/go.mod, the same as in CI.
FROM golang:1.25-alpine AS build
WORKDIR /src

# Dependencies are downloaded in a separate layer, so they are reused while go.mod and go.sum
# do not change.
COPY go.mod go.sum ./
RUN go mod download

COPY . .
# CGO is off, so the programs run on plain Alpine. The timetzdata tag embeds the time zone
# database, so time zones (for example the leaderboard time zone, FR-GAM-10) work in the image.
RUN CGO_ENABLED=0 go build -trimpath -tags timetzdata -o /out/api ./cmd/api \
 && CGO_ENABLED=0 go build -trimpath -tags timetzdata -o /out/worker ./cmd/worker

# --- Run ---
FROM alpine:3.25

# The programs run as an unprivileged user.
RUN adduser -D -H -u 10001 app
COPY --from=build /out/api /out/worker /usr/local/bin/
USER app

# The API listens on APP_PORT (8080 by default); the worker has no port.
EXPOSE 8080
CMD ["api"]
