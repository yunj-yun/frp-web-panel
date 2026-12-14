FROM debian:bookworm-slim

ARG ARCH

RUN apt-get update && DEBIAN_FRONTEND=noninteractive apt-get install -y --no-install-recommends ca-certificates tzdata iproute2 curl bash sqlite3 libstdc++6 && rm -rf /var/lib/apt/lists/*

ENV TZ Asia/Shanghai

WORKDIR /app
COPY ./frp-panel-${ARCH} /app/frp-panel
COPY ./etc /app/etc

RUN ln -sf /app/etc/Shanghai /etc/localtime && mv /app/etc/ca-certificates.crt /etc/ssl/certs/ca-certificates.crt && mkdir -p /data

# web port
EXPOSE 9000

# rpc port
EXPOSE 9001

ENV DB_DSN /data/data.db?_pragma=journal_mode(WAL)

ENTRYPOINT [ "/app/frp-panel" ]

CMD [ "master" ]