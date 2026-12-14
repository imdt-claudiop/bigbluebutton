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
        libcairo2 libcups2t64 libdbus-1-3 libfontconfig1 libglib2.0-0t64 libnss3 \
        libx11-6 libx11-xcb1 libxext6 libxinerama1 libxrender1 libxcb1 \
        fontconfig fonts-arkpandora fonts-crosextra-carlito fonts-crosextra-caladea \
        fonts-noto fonts-noto-cjk fonts-liberation \
    && fc-cache -f \
    && rm -rf /var/lib/apt/lists/*

# Only what converting to PDF needs: no Base, no Java, no extensions, no desktop integration, no
# dictionaries, no help. The unneeded files are removed in the same layer that installs them, or they
# would stay in the image. They are the ones that a headless conversion never loads (found by tracing the
# files opened by the conversions of every format BigBlueButton accepts, with and without speaker notes):
# the integrated help, icon themes other than the default, the dialog definitions of the modules (except Impress, which will not start without its own), Java,
# Base and its database drivers, the Calc solver, the X11 window system plugin, extension tools, and the
# parts of the bundled Python that only build or install packages. The service starts soffice.bin
# directly (not the soffice launcher).
RUN --mount=type=bind,from=fetch,source=/work/libreoffice/DEBS,target=/debs \
    cd /debs && dpkg -i \
        libreoffice26.8_*.deb libreoffice26.8-ure_*.deb \
        libobasis26.8-core_*.deb libobasis26.8-ooofonts_*.deb libobasis26.8-images_*.deb \
        libobasis26.8-en-us_*.deb libobasis26.8-graphicfilter_*.deb \
        libobasis26.8-writer_*.deb libobasis26.8-calc_*.deb libobasis26.8-impress_*.deb \
        libobasis26.8-draw_*.deb libobasis26.8-math_*.deb libobasis26.8-pyuno_*.deb \
        libobasis26.8-python-script-provider_*.deb \
    && ln -s /opt/libreoffice26.8/program/soffice /usr/bin/soffice \
    && cd /opt/libreoffice26.8 \
    && rm -rf help readmes share/gallery share/template share/wizards program/classes \
    && find share/config -maxdepth 1 -name 'images_*.zip' ! -name images_colibre.zip -delete \
    && rm -rf share/config/soffice.cfg/modules/s[cdmw]*/ui share/config/soffice.cfg/modules/BasicIDE/ui share/config/soffice.cfg/modules/db* \
        share/config/soffice.cfg/modules/BasicIDE share/config/soffice.cfg/modules/sabpilot \
        share/config/soffice.cfg/modules/sbibliography share/config/soffice.cfg/modules/scanner \
    && (cd program && rm -f libavmediagtk.so libavmediaqt6.so liblibreofficekitgtk.so libofficebean.so \
        libavmediagst.so libvclplug_genlo.so libdeploymentgui.so libunopkgapp.so libcmdmaillo.so \
        libmysqlclo.so libmysql_jdbclo.so libldapbe2lo.so libdbalo.so libdbaselo.so libdbaxmllo.so \
        libdbpool2.so libodbclo.so libjdbclo.so libhsqldb.so libdbahsqllo.so libsdbc2.so libsdbtlo.so \
        libflatlo.so libcached1.so libbiblo.so libsolverlo.so libClp*.so* libCoin*.so* libCbc*.so* \
        libCgl.so* libOsi*.so* liblpsolve55.so libjavaloaderlo.so libjavavmlo.so libjava_uno.so \
        libjuh.so libjuhx.so libjpipe.so javaldx jvmfwk3rc javavendors.xml JREProperties.class \
        gengal gengal.bin regview unopkg unopkg.bin) \
    && (cd program/python-core-3.13.18/lib && rm -rf pip setuptools ensurepip _distutils_hack idlelib tkinter test lib2to3 turtledemo) \
    && rm -rf /usr/share/doc/libobasis26.8* /usr/share/doc/libreoffice26.8*

RUN groupadd -g 998 bigbluebutton && useradd -u 998 -g 998 -M -d /nonexistent -s /usr/sbin/nologin bigbluebutton
USER 998:998
