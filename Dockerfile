FROM golang:1.27 AS build

WORKDIR /src

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 go build -o /out/api ./cmd/api

FROM golang:1.27

RUN apt-get update && \
    apt-get upgrade -y && \
    rm -rf /var/lib/apt/lists/*

ENV HOME=/home/app
ENV GOCACHE=/home/app/.cache/go-build

RUN useradd --create-home --shell /usr/sbin/nologin app

WORKDIR /app
COPY --from=build /out/api /app/api
COPY --chown=app:app images/go/warmup/main.go /home/app/warmup/main.go

USER app
RUN cd /home/app/warmup && go build -o /home/app/warmup/app main.go && rm -rf /home/app/warmup

EXPOSE 8080

CMD ["/app/api"]
