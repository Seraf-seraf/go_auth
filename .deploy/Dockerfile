# --------------------------------------BUILDER-------------------------------------------------------
FROM --platform=${BUILDPLATFORM} registry.event-horizon.systems/tasurtspb/infra/golang:1.24 AS builder
WORKDIR /go/src/app
COPY . .
ENV CGO_ENABLED=0
RUN apt update  \
    && apt upgrade -y
RUN go get
RUN go mod download
RUN go install -tags 'postgres' github.com/golang-migrate/migrate/v4/cmd/migrate@latest
RUN go build -a -o bin/app cmd/app/main.go && go build -a -o bin/tools cmd/tools/main.go && /go/src/app/bin/tools migrate

# --------------------------------------WORKER-------------------------------------------------------
FROM registry.event-horizon.systems/tasurtspb/infra/alpine:3.22
ARG USER=app
ARG UID=1000
RUN apk add --no-cache curl \
    && addgroup --gid $UID $USER && adduser -u $UID -S $USER -G $USER
COPY --from=builder /go/src/app/bin /app/
COPY --from=builder /go/src/app/web /app/web

ENTRYPOINT ["bash", "-c", " /app/bin/app"]
