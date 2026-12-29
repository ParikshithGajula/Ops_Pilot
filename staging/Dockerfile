FROM golang:1.27 AS build
WORKDIR /src
COPY backend/go.mod backend/go.sum ./
COPY staging/main.go .
RUN CGO_ENABLED=0 go build -o /fixture .
FROM debian:bookworm-slim
COPY --from=build /fixture /fixture
CMD ["/fixture"]
