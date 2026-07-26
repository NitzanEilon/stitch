#!/bin/bash
# -+- coding: UTF-8 -+-

docker volume create stitch-codex || true
docker volume create stitch-history || true
docker volume create gocache || true
docker volume create npmcache || true
