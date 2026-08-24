FROM golang:1.23

WORKDIR /app

COPY go.mod go.sum ./
COPY vendor ./vendor
COPY . .

ENV GOPROXY=off \
    GOSUMDB=off

RUN go build -mod=vendor ./...

CMD ["bash"]
