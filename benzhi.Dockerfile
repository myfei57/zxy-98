FROM golang:1.23

ENV GOPROXY=off
ENV GOSUMDB=off

WORKDIR /app

COPY go.mod go.sum ./
COPY vendor ./vendor
COPY . .

RUN go build -mod=vendor ./...

EXPOSE 8098

CMD ["bash"]
