# The archive as its own repository publishes it, and the door before it.
FROM golang:1.27.5-alpine@sha256:8a75a689dd0c842764e6df05ff6d8a06fd2c2824f3668352f747bef28e6b39fa AS build
WORKDIR /src
COPY go.mod *.go ./
RUN CGO_ENABLED=0 go build -trimpath -ldflags "-s -w" -o /tuer .
FROM ghcr.io/mdopp/archiv:latest@sha256:5ad7c5864e5814a7947af90584c25294fa713b0cb81381d19eeaf5844173c7c0
COPY --from=build /tuer /usr/local/bin/tuer
EXPOSE 8099
ENTRYPOINT ["/usr/local/bin/tuer"]
