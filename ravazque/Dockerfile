# The web app in one binary: the browser app (web/) built first, then embedded in the Go server (server/). Built from the
# repository root, as the other apps' images.
FROM node:26-alpine@sha256:5f34ae846dc28d3666d2929d94301a3cf79ca946c36f467525ee869dfb171e33 AS web
WORKDIR /src
COPY ravazque/web/package.json ravazque/web/package-lock.json web/
RUN cd web && npm ci --no-audit --no-fund
COPY ravazque/web web
COPY ravazque/server/core/data server/core/data
RUN mkdir -p server/internal/web/dist && cd web && npm run build

FROM golang:1.27-alpine@sha256:8a75a689dd0c842764e6df05ff6d8a06fd2c2824f3668352f747bef28e6b39fa AS server
WORKDIR /src/server
COPY ravazque/server/go.mod ./
COPY ravazque/server .
COPY --from=web /src/server/internal/web/dist internal/web/dist
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/ravazque-info ./cmd/ravazque-info && mkdir -p /out/data /out/reports

FROM gcr.io/distroless/static-debian12@sha256:d75cdd72874d4790092fcb1b058493ecf6bb5bf2b2b897045b00ff01d91843f2
COPY --from=server /out/ravazque-info /ravazque-info
# the consent log's volume: uid 1000, as v1's image, so production's existing volume stays writable
COPY --from=server --chown=1000:1000 /out/data /data
# the reports' volume (encrypted analyzed reports, a week from the last use): a new volume takes this owner
COPY --from=server --chown=1000:1000 /out/reports /reports
USER 1000:1000
EXPOSE 8000
# one process: sessions and limits in its memory, reports also on the reports volume
ENTRYPOINT ["/ravazque-info"]
