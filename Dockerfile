FROM golang:1.27.5-alpine@sha256:8a75a689dd0c842764e6df05ff6d8a06fd2c2824f3668352f747bef28e6b39fa AS build
WORKDIR /src
COPY VERSION go.mod cmd/downbad-agent/main.go cmd/downbad-agent/report.go cmd/downbad-agent/services.go ./
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-X main.agentVersion=$(cat VERSION)" -o /agent .

FROM scratch
COPY --from=build /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/ca-certificates.crt
COPY --from=build /agent /overline-agent
USER 65534:65534
ENTRYPOINT ["/overline-agent"]
