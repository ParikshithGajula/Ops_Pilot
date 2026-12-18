FROM node:24 AS web
WORKDIR /app
COPY package*.json ./
RUN npm ci
COPY build.cjs index.html main.tsx Designer.tsx style.css ./
RUN npm test && npm run build
FROM golang:1.27 AS server
WORKDIR /app
COPY go.mod go.sum *.go ./
RUN go test . && CGO_ENABLED=0 go build -o /pilot .
FROM debian:bookworm-slim
COPY --from=server /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/ca-certificates.crt
WORKDIR /app
COPY --from=server /pilot .
COPY --from=web /app/dist ./dist
USER 65532
CMD ["./pilot"]


