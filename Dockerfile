FROM node:24-alpine AS frontend-build

WORKDIR /src/frontend
COPY frontend/package.json frontend/package-lock.json ./
RUN npm ci
COPY frontend/ ./
RUN npm run build

FROM golang:1.26-alpine AS server-build

ARG VERSION=development
WORKDIR /src
COPY go.mod ./
RUN go mod download
COPY backend/ ./backend/
COPY --from=frontend-build /src/backend/internal/web/static/generated ./backend/internal/web/static/generated
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w -X main.version=${VERSION}" -o /out/stitch ./backend/cmd/server

FROM alpine:3.22

RUN addgroup -S stitch && adduser -S stitch -G stitch && mkdir /data && chown stitch:stitch /data
USER stitch
VOLUME ["/data"]
EXPOSE 8080
COPY --from=server-build /out/stitch /usr/local/bin/stitch
ENTRYPOINT ["/usr/local/bin/stitch"]
