FROM golang:1.24

ARG user
ARG uid

RUN useradd -G root -u $uid -d /home/$user $user \
    && mkdir -p /home/$user \
    && chown -R $user:$user /home/$user

WORKDIR /app

COPY . .

RUN chown -R $user:$user /app

RUN apt-get update  \
    && apt-get install -y protobuf-compiler openssh-client git \
    && apt-get clean \
    && rm -rf /var/lib/apt/lists/*

RUN git config --global url."ssh://git@${GOPRIVATE}/".insteadOf "https://${GOPRIVATE}/"

RUN go install google.golang.org/protobuf/cmd/protoc-gen-go@latest
RUN go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest
RUN go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest
RUN go install github.com/fullstorydev/grpcurl/cmd/grpcurl@latest
RUN go install -tags 'postgres' github.com/golang-migrate/migrate/v4/cmd/migrate@latest

USER $user

ENTRYPOINT ["bash", "-c", "bash /app/scripts/compile-programs.sh && tail -f /dev/null"]
