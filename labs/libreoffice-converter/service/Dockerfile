# The conversion service on top of the LibreOffice image. Build it with docker-bake.hcl in the parent
# directory, which supplies the named contexts "libreoffice" (the image) and "speaker-notes".
FROM --platform=$BUILDPLATFORM golang:1.27.3-alpine@sha256:fa3d596898d9f126af7c01d14ee7597bab3f39cccf392ef36b69fe77cd681f18 AS build
ARG TARGETOS
ARG TARGETARCH
WORKDIR /src
COPY go.mod ./
COPY main.go ./
RUN CGO_ENABLED=0 GOOS=$TARGETOS GOARCH=$TARGETARCH go build -trimpath -ldflags="-s -w" -o /converter .

FROM libreoffice
USER root
COPY --from=build /converter /usr/local/bin/converter
# The scripts that save the speaker notes, as the bbb-libreoffice package ships them
COPY --from=speaker-notes --chmod=0644 speaker-notes.py /opt/bbb-speaker-notes/speaker-notes.py
RUN chmod 0755 /opt/bbb-speaker-notes
USER 998:998
ENV SOCKET=/run/office-conversion/conversion.sock
ENTRYPOINT ["/usr/local/bin/converter"]
HEALTHCHECK --interval=10s CMD ["/usr/local/bin/converter", "healthcheck"]
