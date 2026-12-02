FROM golang:1.27-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /pedidos-dilda .

FROM alpine:3.22
RUN apk add --no-cache ca-certificates
COPY --from=build /pedidos-dilda /app/pedidos-dilda
WORKDIR /app
VOLUME /app/pb_data
EXPOSE 8090
CMD ["/app/pedidos-dilda", "serve", "--http=0.0.0.0:8090", "--dir=/app/pb_data"]
