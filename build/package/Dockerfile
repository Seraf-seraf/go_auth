FROM golang:1.24

WORKDIR /app

RUN apt-get update  \
    && apt-get install -y protobuf-compiler openssh-client git \
    && rm -rf /var/lib/apt/lists/*

RUN go install google.golang.org/protobuf/cmd/protoc-gen-go@latest
RUN go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest
RUN go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest

RUN git config --global url."ssh://git@gitlab.event-horizon.systems/".insteadOf "https://gitlab.event-horizon.systems/"

ENTRYPOINT ["tail", "-f", "/dev/null"]
