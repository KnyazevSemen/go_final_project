FROM ubuntu:latest

RUN apt-get update && apt-get install -y wget ca-certificates

ARG GO_VERSION=1.26.5
RUN wget https://go.dev/dl/go${GO_VERSION}.linux-amd64.tar.gz -O /tmp/go.tar.gz && \
    tar -C /usr/local -xzf /tmp/go.tar.gz && \
    rm /tmp/go.tar.gz

ENV PATH=/usr/local/go/bin:$PATH
ENV CGO_ENABLED=0

WORKDIR /app

COPY go.mod go.sum ./

RUN go mod download

COPY . .

RUN go build -o scheduler ./main.go

EXPOSE 7540

CMD ["./scheduler"]