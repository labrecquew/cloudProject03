# Keep the compiler, tests and C toolchain in the build stage.
FROM golang:1.27.1-alpine3.24@sha256:8a5910f31396cd4d89662f56c68b3ae31d374308270a1c3bd96672ee5ed43414 AS build
WORKDIR /src
RUN apk add --no-cache ca-certificates gcc musl-dev
COPY go.mod go.sum ./
RUN go mod download
COPY *.go ./
COPY cmd/ ./cmd/
RUN CGO_ENABLED=1 go test -race -count=1 -timeout 120s ./...
RUN CGO_ENABLED=0 go build -buildvcs=false -trimpath -ldflags="-s -w" -o /out/cloudproject03 . \
 && CGO_ENABLED=0 go build -buildvcs=false -trimpath -ldflags="-s -w" -o /out/fixture ./cmd/fixture

FROM scratch AS fixture
COPY --from=build /out/fixture /fixture
USER 65532:65532
ENTRYPOINT ["/fixture"]

FROM scratch AS app
COPY --from=build /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/ca-certificates.crt
COPY --from=build /out/cloudproject03 /cloudproject03
USER 65532:65532
ENTRYPOINT ["/cloudproject03"]
