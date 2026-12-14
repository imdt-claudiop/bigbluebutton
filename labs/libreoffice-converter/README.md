# LibreOffice converter (prototype)

One LibreOffice conversion service for Docker Compose, meant to replace the Collabora `office-conversion` service (issue 27119).

- `libreoffice.placeholder.sh`: downloads the pinned TDF debs (amd64 or arm64) and checks their sha256.
- `image/`: the LibreOffice image (TDF debs, package-host fonts, `fc-cache` at build time, trimmed).
- `service/`: the Go server. HTTP on a Unix socket, one LibreOffice process per document, timeout, cap on simultaneous jobs. Returns a tar with the PDF and, on request, the speaker notes. It also builds the user profile every job starts from.
- `client/convert-service.sh`: same arguments as `convert-local.sh` (in, out, format, timeout, notes dir).
- `test/run-conversions.sh`: converts sample documents through the service from a client container.

Build from the repository root: `docker buildx bake -f labs/libreoffice-converter/docker-bake.hcl`.

## Isolation of each conversion

The service starts LibreOffice (and the notes interpreter) through itself: `converter jail ...` closes the process in and then replaces itself with the program. It needs no capability. Run the container read-only, with `--cap-drop ALL`, `no-new-privileges`, no network, and Docker's default seccomp profile.

| Barrier | What it does |
|---|---|
| Landlock (go-landlock, best effort) | Reads only LibreOffice, its libraries, fonts and a few system files; writes only the job directory; can make sockets in `/tmp` (LibreOffice makes its IPC pipe there) and nothing else; no execution outside LibreOffice; no TCP bind or connect; no signal or abstract-socket traffic out of the domain. |
| seccomp (signal filter) | `kill` and `tgkill` only on the process itself; `tkill`, `pidfd_send_signal`, `rt_sigqueueinfo` and `rt_tgsigqueueinfo` fail with `EPERM`. Stopping LibreOffice is the service's job, from outside. |
| Resource limits | Address space (`JOB_MEMORY_MB`, 3072), CPU seconds (the job's timeout plus 5), file size (`JOB_FILE_MB`, 1024), processes and threads of the user (`JOB_PROCESSES`, 128), open files, no core files. |
| Profile settings | Macros off, active content off, links not updated. |

What the kernel cannot enforce is named in the log line each job prints (`landlock abi=N not enforced: ...`) and once at start. With `REQUIRE_LANDLOCK=1` a kernel without Landlock refuses to start jobs.

Not done yet: the escape-test matrix, and comparing with the current Collabora service.
