FROM node:22.13.1-bookworm-slim
WORKDIR /load
COPY run.mjs .
USER 65534:65534
ENTRYPOINT ["node", "/load/run.mjs"]
