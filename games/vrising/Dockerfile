# no arm builds
FROM steamcmd/steamcmd:ubuntu-22@sha256:3c8b722216fa61257becadfa6951acb0ed68b6cc639e16b89f3a83384d867b3b
LABEL maintainer="Tim Chaubet"
VOLUME ["/mnt/vrising/server", "/mnt/vrising/persistentdata"]

ARG DEBIAN_FRONTEND="noninteractive"

RUN useradd -m steam && cd /home/steam && \
    echo steam steam/question select "I AGREE" | debconf-set-selections && \
    echo steam steam/license note '' | debconf-set-selections && \
    apt update && \
    apt install -y software-properties-common && \
    add-apt-repository multiverse && \
    apt install -y gdebi-core  \
                   libgl1-mesa-glx:i386 \
                   wget xvfb

RUN apt update && \
    wget -nc -O /etc/apt/keyrings/winehq-archive.key https://dl.winehq.org/wine-builds/winehq.key && \
    wget -NP /etc/apt/sources.list.d/ https://dl.winehq.org/wine-builds/ubuntu/dists/jammy/winehq-jammy.sources && \
    apt update && \
    apt install --install-recommends -y winehq-stable winbind winetricks

COPY start.sh /start.sh
RUN chmod +x /start.sh
CMD ["/start.sh"]
