# Imagen con makensis para crear el instalador de Windows desde Linux sin
# instalar nada en el sistema (la construye scripts/makensis.sh con podman o
# docker). Debian fijado por digest; NSIS es el de esa versión de Debian.
FROM docker.io/library/debian:trixie-slim@sha256:ab3b3c8c5159eebfca4376430132d53c4d425f869c765ecbe47177a030da575d
ARG DEBIAN_FRONTEND=noninteractive
RUN apt-get update \
	&& apt-get install -y --no-install-recommends nsis \
	&& rm -rf /var/lib/apt/lists/*
ENTRYPOINT ["makensis"]
