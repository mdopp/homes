# Built on the device itself, from the branch: the experiment publishes no
# image. What it does is the Containerfile's, on a source it fetches.
FROM golang:1.27.5-alpine@sha256:8a75a689dd0c842764e6df05ff6d8a06fd2c2824f3668352f747bef28e6b39fa AS build
ARG BUILD_VERSION=dev
RUN apk add --no-cache ca-certificates git
# Home Assistant OS' builder knows no git source for ADD; a new version fetches anew
RUN echo "$BUILD_VERSION" && git clone -q --depth 1 --branch experiment-ha-app https://github.com/mdopp/homes.git /src
WORKDIR /src
RUN CGO_ENABLED=0 go build -ldflags "-s -w -X main.Version=$BUILD_VERSION" -o /homes ./cmd/homes
ARG KOBO_VOM=2026-12-29
RUN cd kobo && CGO_ENABLED=0 GOOS=linux GOARCH=arm GOARM=7 GOTOOLCHAIN=go1.23.12 go build -trimpath -buildvcs=false -ldflags "-s -w -X main.gebaut=$KOBO_VOM" -o /kobo . && gzip -9n /kobo && tar -C wurzel -cf /kobo.tar etc usr
FROM scratch
COPY --from=build /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/ca-certificates.crt
COPY --from=build /homes /homes
COPY --from=build /kobo.gz /kobo.tar /
EXPOSE 8650 8099
ENTRYPOINT ["/homes"]
