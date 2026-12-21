FROM golang:1.27 AS build

WORKDIR /src

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 go build -o /out/api ./cmd/api

FROM golang:1.27

ENV HOME=/home/app

RUN useradd --create-home --shell /usr/sbin/nologin app

WORKDIR /app
COPY --from=build /out/api /app/api

USER app
EXPOSE 8080

CMD ["/app/api"]
