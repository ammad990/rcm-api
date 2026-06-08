FROM golang:1.24.5-alpine AS builder

WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
COPY .env .env
RUN GOMAXPROCS=$(nproc) CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -ldflags="-s -w" -trimpath -o main .
RUN ls -la /app/handlers/download

FROM golang:1.24.5-alpine

RUN apk add --no-cache tzdata
ENV TZ=America/Chicago

WORKDIR /app
COPY --from=builder /app/main /main
COPY --from=builder /app/.env /app/.env
COPY --from=builder /app/handlers/download/ARProactiveLogo.png /app/handlers/download/ARProactiveLogo.png
COPY --from=builder /app/handlers/workflows/ARProactiveLogo.png /app/handlers/workflows/ARProactiveLogo.png
COPY --from=builder /app/arp.proto /app/arp.proto
RUN go install github.com/fullstorydev/grpcurl/cmd/grpcurl@latest
RUN chmod +x /main
EXPOSE 50051

CMD ["/main"]