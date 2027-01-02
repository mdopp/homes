# Built on the device itself, from the branch, as Homes is.
FROM golang:1.27.5-alpine@sha256:8a75a689dd0c842764e6df05ff6d8a06fd2c2824f3668352f747bef28e6b39fa AS build
ARG BUILD_VERSION=dev
RUN apk add --no-cache git
RUN echo "$BUILD_VERSION" && git clone -q --depth 1 --branch experiment-ha-app https://github.com/mdopp/homes.git /src
WORKDIR /src
RUN CGO_ENABLED=0 go build -trimpath -ldflags "-s -w" -o /homes-setup ./cmd/homes-setup
FROM scratch
COPY --from=build /homes-setup /homes-setup
EXPOSE 8099
ENTRYPOINT ["/homes-setup"]
