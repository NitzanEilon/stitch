ARG IMAGE=golang
FROM ${IMAGE}

ENV GOPATH=/go dUID=1000 dGID=1000

RUN apt-get update \
 && apt-get install -y --no-install-recommends \
# build dependencies (CGO)
    build-essential \
# SQLite dependencies
    libsqlite3-dev libicu-dev sqlite3 \
# dev tooling
    file jq man tmux \
 && apt-get -y autoremove --purge \
 && apt-get -y clean \
 && rm -rf /var/lib/apt/lists/* /tmp/* /var/tmp/* \
 && for i in /codex /go /history; do mkdir $i && chown -R $dUID:$dGID $i; done \
 && go install github.com/go-delve/delve/cmd/dlv@latest \
 && go install golang.org/x/tools/gopls@latest
