FROM golang:1.27.5-alpine@sha256:8a75a689dd0c842764e6df05ff6d8a06fd2c2824f3668352f747bef28e6b39fa AS build
RUN apk add --no-cache ca-certificates
WORKDIR /src
COPY go.mod ./
COPY . .
RUN CGO_ENABLED=0 go build -ldflags "-s -w -X main.Version=${VERSION:-dev}" -o /homes ./cmd/homes
# the program for a Kobo (kobo/), which fetches it from Homes: built as
# kobo/bauen.sh does, byte for byte, because it is told by its sum. Go 1.23 is
# the last for its kernel; the toolchain's own sum is checked by Go
ARG KOBO_VOM=2026-12-29
RUN cd kobo && CGO_ENABLED=0 GOOS=linux GOARCH=arm GOARM=7 GOTOOLCHAIN=go1.23.12 go build -trimpath -buildvcs=false -ldflags "-s -w -X main.gebaut=$KOBO_VOM" -o /kobo . && gzip -9n /kobo && tar -C wurzel -cf /kobo.tar etc usr
# the licenses of what is inside, read from what was just linked; a part that may not simply be named stops the build
RUN go run ./scripts/lizenzen . ./cmd/homes kobo . > /THIRD_PARTY.txt
FROM scratch
# the roots a page in the internet is checked against (Aus Link merken,
# Share → Homes, the podcasts' Apple lookup): without them every https
# address was "Das Zertifikat der Seite stimmt nicht"
COPY --from=build /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/ca-certificates.crt
COPY LICENSE NOTICE /licenses/
COPY --from=build /THIRD_PARTY.txt /licenses/
COPY --from=build /homes /homes
COPY --from=build /kobo.gz /kobo.tar /
EXPOSE 8650
ENTRYPOINT ["/homes"]
