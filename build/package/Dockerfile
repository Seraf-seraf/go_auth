FROM golang:1.24

ARG user
ARG uid

RUN apt update && apt upgrade -y && apt install -y git openssh-client \
    && useradd -G root -u $uid -d /home/$user $user \
    && mkdir -p /home/$user \
    && chown -R $user:$user /home/$user

WORKDIR /app

COPY .. .

RUN chown -R $user:$user /app

RUN go install -tags 'postgres' github.com/golang-migrate/migrate/v4/cmd/migrate@latest
RUN git config --global url."ssh://git@gitlab.event-horizon.systems/".insteadOf "https://gitlab.event-horizon.systems/"

RUN chmod +x ./scripts/compile-programs.sh

USER $user

ENTRYPOINT ["bash", "-c", "bash /app/scripts/compile-programs.sh && /app/bin/tools migrate up && /app/bin/app"]
