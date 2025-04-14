FROM golang:1.24

ARG user
ARG uid

RUN useradd -G root -u $uid -d /home/$user $user \
    && mkdir -p /home/$user \
    && chown -R $user:$user /home/$user

WORKDIR /app

COPY .. .

RUN chown -R $user:$user /app

RUN apt-get update  \
    && apt-get install -y openssh-client git \
    && apt-get clean \
    && rm -rf /var/lib/apt/lists/*

RUN git config --global url."ssh://git@${GOPRIVATE}/".insteadOf "https://${GOPRIVATE}/"

RUN go install -tags 'postgres' github.com/golang-migrate/migrate/v4/cmd/migrate@latest

RUN chmod +x ./scripts/generate-self-signed-certificates.sh
RUN chmod +x ./scripts/compile-programs.sh

USER $user

ENTRYPOINT ["bash", "-c", "bash /app/scripts/compile-programs.sh && tail -f /dev/null"]
