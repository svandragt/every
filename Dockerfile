FROM node:24-bookworm-slim AS ui
WORKDIR /app
COPY package*.json ./
RUN npm ci
COPY index.html vite.config.js ./
COPY src src
COPY public public
RUN npm run build
FROM golang:1.25-bookworm AS build
WORKDIR /app
COPY go.* ./
RUN go mod download
COPY main.go .
COPY --from=ui /app/dist dist
RUN go build -o /every .
FROM debian:bookworm-slim
COPY --from=build /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/
COPY --from=build /every /every
RUN mkdir /data && chown 65532 /data
USER 65532
ENV ADDR=:8787 DB_PATH=/data/every.db
ENTRYPOINT ["/every"]
