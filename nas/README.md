# Homes on a NAS

An experiment (homes#702): Home Assistant, Homes and Homes Setup from one
file, on any machine with Docker. Nothing of it is released.

1. Make a folder on the NAS, put [`compose.yaml`](compose.yaml) into it and
   start it as a project (Synology: Container Manager → Project; elsewhere
   `docker compose up -d`).
2. Open `http://<the NAS>:8650` at home and follow the page: make the first
   account in Home Assistant, sign in with it, wait about a minute.
3. Homes is in Home Assistant's menu, with *Homes Setup* for new devices,
   persons, guests, displays and services.

Music on the loudspeakers: delete the line `profiles: [musik]` and start the
project again. Home Assistant finds it, Homes Setup offers it.

## What holds

- **Who is the first admin:** an administrator of Home Assistant, by signing
  in there. Homes sees no password. It keeps a key of its own, listed in that
  person's profile in Home Assistant as „Homes“; deleting it there shuts
  Homes out.
- **What is open to the network:** port 8650 (the first page, displays,
  guests' links) and Home Assistant's 8123. The menu's door (8097) and Homes
  Setup (8096) answer this machine only, and only with a key.
- **What Homes writes of Home Assistant's:** its own extension's folder, no
  other. A new Homes brings a new one; Home Assistant takes it at its next
  start.
- **Everything kept** lies in the folder: backing it up backs up all.

## Limits

- Plain http: do not forward these ports to the internet. From outside, use
  the NAS' VPN.
- The Android app pairs only with a Homes beside Laib.
- Needs Docker on Linux with host networking, as Home Assistant itself does.

`scripts/nas/pruefen.sh` does these steps with real Docker; the workflow
`nas` runs it.
