# LibreOffice from the deb bundle of The Document Foundation, for amd64 and arm64.
# Build with the directory labs/libreoffice-converter as the context.
FROM ubuntu:24.04@sha256:168a88cc61bdd95c8f871e3903d4e0a525e340c2b28a70dadd6d1503ecc7c391 AS fetch
ARG TARGETARCH
# hadolint ignore=DL3008
RUN apt-get update && apt-get install -y --no-install-recommends ca-certificates curl \
    && rm -rf /var/lib/apt/lists/*
WORKDIR /work
COPY libreoffice.placeholder.sh /work/
RUN sh libreoffice.placeholder.sh "$TARGETARCH"

FROM ubuntu:24.04@sha256:168a88cc61bdd95c8f871e3903d4e0a525e340c2b28a70dadd6d1503ecc7c391

# Libraries soffice.bin needs, and the fonts the package hosts have (bbb-libreoffice-docker depends on
# the same list); fonts and fontconfig cache are made here because the root file system is read-only
# at run time.
# hadolint ignore=DL3008
RUN apt-get update && apt-get install -y --no-install-recommends \
        libcairo2 libcups2t64 libdbus-1-3 libdbus-glib-1-2 libfontconfig1 libgl1 libglib2.0-0t64 \
        libnss3 libsm6 libx11-6 libx11-xcb1 libxext6 libxinerama1 libxrandr2 libxrender1 libxslt1.1 \
        libxt6t64 libxcb1 \
        fontconfig fonts-arkpandora fonts-crosextra-carlito fonts-crosextra-caladea \
        fonts-noto fonts-noto-cjk fonts-liberation \
    && fc-cache -f \
    && rm -rf /var/lib/apt/lists/*

# Only what converting to PDF needs: no Base, no Java, no extensions, no desktop integration, no
# dictionaries, no help
RUN --mount=type=bind,from=fetch,source=/work/libreoffice/DEBS,target=/debs \
    cd /debs && dpkg -i \
        libreoffice26.8_*.deb libreoffice26.8-ure_*.deb \
        libobasis26.8-core_*.deb libobasis26.8-ooofonts_*.deb libobasis26.8-images_*.deb \
        libobasis26.8-en-us_*.deb libobasis26.8-graphicfilter_*.deb \
        libobasis26.8-writer_*.deb libobasis26.8-calc_*.deb libobasis26.8-impress_*.deb \
        libobasis26.8-draw_*.deb libobasis26.8-math_*.deb libobasis26.8-pyuno_*.deb \
        libobasis26.8-python-script-provider_*.deb \
    && ln -s /opt/libreoffice26.8/program/soffice /usr/bin/soffice \
    && (cd /opt/libreoffice26.8/program && rm -f libavmediagtk.so libavmediaqt6.so liblibreofficekitgtk.so libofficebean.so) \
    && rm -rf /opt/libreoffice26.8/share/gallery /opt/libreoffice26.8/share/template \
        /opt/libreoffice26.8/readmes /usr/share/doc/libobasis26.8* /usr/share/doc/libreoffice26.8*

RUN groupadd -g 998 bigbluebutton && useradd -u 998 -g 998 -M -d /nonexistent -s /usr/sbin/nologin bigbluebutton
USER 998:998
