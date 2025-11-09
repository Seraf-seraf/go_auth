FROM --platform=${BUILDPLATFORM} registry.event-horizon.systems/tasurtspb/infra/golang:1.24

ARG USER=app
ARG UID=1000

RUN useradd -G root -u $uid -d /home/$user $user \
    && mkdir -p /home/$user \
    && chown -R $user:$user /home/$user

WORKDIR /app

COPY .. .

RUN chown -R $user:$user /app

RUN apt update  \
    && apt upgrade -y
RUN go mod download

RUN go install -tags 'postgres' github.com/golang-migrate/migrate/v4/cmd/migrate@latest

RUN chmod +x ./scripts/compile-programs.sh

USER $user

ENTRYPOINT ["bash", "-c", "bash /app/scripts/compile-programs.sh && /app/bin/tools migrate up && /app/bin/app"]
