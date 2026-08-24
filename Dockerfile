FROM --platform=$BUILDPLATFORM golang:1.23-bookworm AS build
ARG TARGETOS
ARG TARGETARCH
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=${TARGETOS:-linux} GOARCH=${TARGETARCH:-amd64} go build -trimpath -o /out/screening ./cmd/server

FROM debian:bookworm-slim
RUN useradd --system --uid 10001 app && mkdir -p /data && chown app:app /data
WORKDIR /app
COPY --from=build /out/screening /app/screening
COPY migrations /app/migrations
ENV ADDR=:8080 DATABASE_URL=/data/screening.db SESSION_TTL=12h WORKER_INTERVAL=2s
USER app
EXPOSE 8080
ENTRYPOINT ["/app/screening"]
