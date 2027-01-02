#!/bin/bash
# nas/compose.yaml as its page tells a person to use it; CI, and any machine with Docker and the e2e browser.
set -eu
cd "$(dirname "$0")/../.."
hier=$PWD; dort=$(mktemp -d); mkdir -p /tmp/nas-bilder
cp nas/compose.yaml "$dort"; cd "$dort"
export HOMES_IMAGE=homes:nas
ende() { r=$?; docker compose logs homes setup --no-log-prefix | tail -40; [ $r = 0 ] || docker compose logs homeassistant --no-log-prefix | tail -40; docker compose down -t 5; exit $r; }
trap ende EXIT
docker compose up -d
wer=$(ip -4 route get 1.1.1.1 | grep -oE 'src [0-9.]+' | cut -d' ' -f2) # as a phone in the network comes in
(cd "$hier/e2e" && node nas-anfang.mjs "$wer" /tmp/nas-bilder)
# nobody but this machine finds the menu's door; nothing of the pages is open beside it
! curl -s -m 3 -o /dev/null "http://$wer:8097/bereit" || { echo "the menu's door is open to the network"; exit 1; }
! curl -s -m 3 -o /dev/null "http://$wer:8096/healthz" || { echo "Homes Setup is open to the network"; exit 1; }
[ "$(curl -s -o /dev/null -w '%{http_code}' "http://$wer:8650/ha-app")" = 404 ]
# both started anew: still there, and nobody is asked again
docker compose restart -t 10
for i in $(seq 60); do curl -s "http://$wer:8650/stand" | grep -q fertig && break; sleep 2; done
curl -s "http://$wer:8650/stand" | grep fertig
docker stats --no-stream --format '{{.Name}} {{.MemUsage}}'
