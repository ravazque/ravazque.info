# The awards in one static binary (templates, CSS and texts embedded). Built from the repository root: it needs
# server/ for the shared 42 client and rules (go.mod's replace).
FROM golang:1.27-alpine@sha256:70bd7ddea8b6cbe5d6943cde279d6b67feb10cc924fb9100d1d8757c1575b280 AS build
WORKDIR /src/awards
COPY server/go.mod /src/server/
COPY awards/go.mod awards/go.sum ./
RUN go mod download
COPY server /src/server
COPY awards .
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/awards ./cmd/awards && mkdir -p /out/data

FROM gcr.io/distroless/static-debian12@sha256:d75cdd72874d4790092fcb1b058493ecf6bb5bf2b2b897045b00ff01d91843f2
COPY --from=build /out/awards /awards
# the database's volume (awards.db): a new volume takes this owner
COPY --from=build --chown=1000:1000 /out/data /data
USER 1000:1000
EXPOSE 8000
ENTRYPOINT ["/awards"]
