# The web app in one binary: the browser app (web/) built first, then embedded in the Go server (server/). Built from the
# repository root, as the other apps' images.
FROM node:26-alpine@sha256:6bd9ab43c0ec0190ca7b2d193906cb8b7edf6e7f4afa43ddeccd6452710bffb5 AS web
WORKDIR /src
COPY ravazque/web/package.json ravazque/web/package-lock.json web/
RUN cd web && npm ci --no-audit --no-fund
COPY ravazque/web web
COPY ravazque/server/core/data server/core/data
RUN mkdir -p server/internal/web/dist && cd web && npm run build

FROM golang:1.27-alpine@sha256:116c17d8c68fa18fe4d06e6701246279c4640780f2b45d91282fa33b3bc8e3b1 AS server
WORKDIR /src/server
COPY ravazque/server/go.mod ./
COPY ravazque/server .
COPY --from=web /src/server/internal/web/dist internal/web/dist
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/ravazque-info ./cmd/ravazque-info && mkdir -p /out/data /out/reports

FROM gcr.io/distroless/static-debian12@sha256:d75cdd72874d4790092fcb1b058493ecf6bb5bf2b2b897045b00ff01d91843f2
COPY --from=server /out/ravazque-info /ravazque-info
# the consent log's volume: uid 1000, as v1's image, so production's existing volume stays writable
COPY --from=server --chown=1000:1000 /out/data /data
# the reports' volume (encrypted analysed reports, a week from the last use): a new volume takes this owner
COPY --from=server --chown=1000:1000 /out/reports /reports
USER 1000:1000
EXPOSE 8000
# one process: sessions and limits in its memory, reports also on the reports volume
ENTRYPOINT ["/ravazque-info"]
