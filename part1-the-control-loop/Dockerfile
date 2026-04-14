FROM golang:1.22 AS build
WORKDIR /src
COPY go.mod go.sum* ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" \
    -o /out/configmap-controller ./cmd/configmap-controller

FROM gcr.io/distroless/static:nonroot
COPY --from=build /out/configmap-controller /configmap-controller
USER nonroot:nonroot
ENTRYPOINT ["/configmap-controller"]
