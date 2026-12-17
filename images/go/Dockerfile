FROM golang:1.27

COPY warmup/main.go /opt/warmup/main.go
RUN cd /opt/warmup && \
    GOCACHE=/opt/gocache go build -o /opt/warmup/app main.go && \
    rm -rf /opt/warmup

WORKDIR /code
