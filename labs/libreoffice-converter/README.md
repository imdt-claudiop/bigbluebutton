# LibreOffice converter (prototype)

One LibreOffice conversion service for Docker Compose, meant to replace the Collabora `office-conversion` service (issue 27119).

- `libreoffice.placeholder.sh`: downloads the pinned TDF debs (amd64 or arm64) and checks their sha256.
- `image/`: the LibreOffice image (TDF debs, package-host fonts, `fc-cache` at build time, trimmed).
- `service/`: the Go server. HTTP on a Unix socket, one LibreOffice process per document, timeout, cap on simultaneous jobs. Returns a tar with the PDF and, on request, the speaker notes.
- `client/convert-service.sh`: same arguments as `convert-local.sh` (in, out, format, timeout, notes dir).
- `test/run-conversions.sh`: converts sample documents through the service from a client container.

Build from the repository root: `docker buildx bake -f labs/libreoffice-converter/docker-bake.hcl`.

Not done yet: Landlock and seccomp helper, macros off, external links off, rlimits.
