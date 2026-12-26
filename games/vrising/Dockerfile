# no arm builds
FROM steamcmd/steamcmd:ubuntu-22@sha256:f6de0eaf4b4ad6e05036fde0810a3a0d058f69e1c217e5b9b4ccebb7ba31a452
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
