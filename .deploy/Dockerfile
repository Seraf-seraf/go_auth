# --------------------------------------BUILDER-------------------------------------------------------
FROM --platform=${BUILDPLATFORM} registry.event-horizon.systems/tasurtspb/infra/golang:1.24 AS builder

ARG CI_SERVER_HOST
ARG CI_JOB_TOKEN

WORKDIR /go/src/app
COPY . .

RUN apt update  \
    && apt upgrade -y

ENV CGO_ENABLED=0
ENV GOPRIVATE=${CI_SERVER_HOST}/*

RUN git config --global url."https://gitlab-ci-token:${CI_JOB_TOKEN}@${CI_SERVER_HOST}".insteadOf "https://${CI_SERVER_HOST}" \
    && git config --global http.https://${CI_SERVER_HOST}.extraheader "Authorization: Basic $(echo -n "gitlab-ci-token:${CI_JOB_TOKEN}" | base64)"

RUN git config --global url."https://gitlab-ci-token:${CI_JOB_TOKEN}@${CI_SERVER_HOST}".insteadOf "https://${CI_SERVER_HOST}"

RUN go mod download
RUN go install -tags 'postgres' github.com/golang-migrate/migrate/v4/cmd/migrate@latest
RUN go build -a -o bin/app cmd/app/main.go
RUN go build -a -o bin/tools cmd/tools/main.go
#RUN /go/src/app/bin/tools migrate - перенести в докер компос entrypoint

# --------------------------------------WORKER-------------------------------------------------------
FROM registry.event-horizon.systems/tasurtspb/infra/alpine:3.22

ARG USER=app
ARG UID=1000

RUN apk add --no-cache curl \
    && addgroup --gid $UID $USER && adduser -u $UID -S $USER -G $USER

WORKDIR /app

COPY --from=builder /go/src/app/bin/app .
COPY --from=builder /go/src/app/bin/tools .
COPY --from=builder /go/src/app/web ./web
COPY --from=builder /go/src/app/internal/database/migrations ./internal/database/migrations

USER $USER

ENTRYPOINT ["/app/tools", "migrate", "&&", "/app/bin/app"]
