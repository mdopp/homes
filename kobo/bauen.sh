#!/bin/sh
# bauen.sh <server> <where to>: KoboRoot.tgz, which the Kobo unpacks over itself
set -eu
cd "$(dirname "$0")"
T=$(mktemp -d); trap 'rm -rf "$T"' EXIT
cp -r wurzel/. "$T"
CGO_ENABLED=0 GOOS=linux GOARCH=arm GOARM=7 GOTOOLCHAIN=go1.23.12 go build -trimpath -ldflags "-s -w -X main.gebaut=$(date -u +%F)" -o "$T/usr/local/homes/kobo" .
chmod 755 "$T"/usr/local/homes/*
mkdir -p "$T/mnt/onboard/.adds/homes"
echo "$1" > "$T/mnt/onboard/.adds/homes/server.txt"
: > "$T/mnt/onboard/.adds/homes/test"
tar -C "$T" --owner=0 --group=0 --numeric-owner --format=gnu -czf "$2" ./etc ./usr ./mnt
