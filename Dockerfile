FROM golang:1.22-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/service .
FROM alpine:3.21
COPY --from=build /out/service /usr/local/bin/service
USER 65532:65532
EXPOSE 8080 9090
ENTRYPOINT ["/usr/local/bin/service"]
