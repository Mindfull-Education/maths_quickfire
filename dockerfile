FROM golang:1.26 AS builder

WORKDIR /maths_quickfire

COPY go.mod ./
RUN go mod download

COPY . .

RUN go build -o maths_quickfire .

CMD ["./maths_quickfire"]