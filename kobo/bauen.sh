#!/bin/sh
# bauen.sh <server> <where to>: KoboRoot.tgz, which the Kobo unpacks over itself
set -eu
cd "$(dirname "$0")"
# the program as in the Containerfile, byte for byte: the Kobo tells a newer one by its sum
VOM=$(git log -1 --format=%cs -- .)
T=$(mktemp -d); trap 'rm -rf "$T"' EXIT
cp -r wurzel/. "$T"
CGO_ENABLED=0 GOOS=linux GOARCH=arm GOARM=7 GOTOOLCHAIN=go1.23.12 go build -trimpath -buildvcs=false -ldflags "-s -w -X main.gebaut=$VOM" -o "$T/usr/local/homes/kobo" .
echo "$1" > "$T/usr/local/homes/server.txt"
chmod 755 "$T/usr/local/homes/start" "$T/usr/local/homes/lauf" "$T/usr/local/homes/wlan"
tar -C "$T" --owner=0 --group=0 --numeric-owner --format=gnu -czf "$2" ./etc ./usr
