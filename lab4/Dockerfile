FROM golang:1.19 AS build-stage

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY *.go ./
COPY internal/ ./internal/

RUN CGO_ENABLED=0 GOOS=linux go build -o /docker-lab4

FROM build-stage AS run-test-stage
RUN go test -v ./...

FROM gcr.io/distroless/base-debian11 AS build-release-stage

WORKDIR /

COPY --from=build-stage /docker-lab4 /docker-lab4
COPY records.json /records.json

USER nonroot:nonroot

EXPOSE 53/udp
EXPOSE 53/tcp

ENTRYPOINT ["/docker-lab4"]
