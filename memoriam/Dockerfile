# Memoriam in one static binary (templates, CSS and JS embedded). Built from the repository root: it needs ravazque/server/ for
# the shared 42 client and rules (go.mod's replace).
FROM golang:1.27-alpine@sha256:116c17d8c68fa18fe4d06e6701246279c4640780f2b45d91282fa33b3bc8e3b1 AS build
WORKDIR /src/memoriam
COPY ravazque/server/go.mod /src/ravazque/server/
COPY memoriam/go.mod ./
RUN go mod download
COPY ravazque/server /src/ravazque/server
COPY memoriam .
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/memoriam ./cmd/memoriam && mkdir -p /out/data

FROM gcr.io/distroless/static-debian12@sha256:d75cdd72874d4790092fcb1b058493ecf6bb5bf2b2b897045b00ff01d91843f2
COPY --from=build /out/memoriam /memoriam
# the volume (people.json, photos/): a new volume takes this owner
COPY --from=build --chown=1000:1000 /out/data /data
USER 1000:1000
EXPOSE 8000
ENTRYPOINT ["/memoriam"]
