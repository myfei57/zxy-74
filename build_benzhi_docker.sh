#!/usr/bin/env sh
set -eu
cd "$(dirname "$0")"
docker build -f benzhi.Dockerfile -t steelpickle:latest .
