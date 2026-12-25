FROM golang:1.26-alpine@sha256:4d2cf55d41880773be5cf6ad35fbdd53d3555d44e476a7892594482eac973bbe AS build
WORKDIR /src
COPY go.mod cmd/downbad-agent/main.go cmd/downbad-agent/report.go cmd/downbad-agent/services.go ./
RUN CGO_ENABLED=0 go build -trimpath -o /agent .

FROM scratch
COPY --from=build /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/ca-certificates.crt
COPY --from=build /agent /overline-agent
USER 65534:65534
ENTRYPOINT ["/overline-agent"]
