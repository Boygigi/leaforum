FROM ubuntu:22.04

COPY leaforum-linux-amd64 /usr/local/bin/leaforum
WORKDIR /app

ENTRYPOINT ["/usr/local/bin/leaforum"]