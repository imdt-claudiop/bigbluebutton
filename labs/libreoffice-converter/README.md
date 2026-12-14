# LibreOffice converter (prototype)

One LibreOffice conversion service for Docker Compose, meant to replace the Collabora `office-conversion` service (issue 27119).

- `libreoffice.placeholder.sh`: downloads the pinned TDF debs (amd64 or arm64) and checks their sha256.
- `image/`: the LibreOffice image (TDF debs, package-host fonts, `fc-cache` at build time, trimmed to what a headless conversion loads).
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

## Image size

Measured as the sum of the layer tars (`docker image inspect` is not reliable with the containerd snapshotter), compressed with gzip -6 per layer.

| Image | amd64 uncompressed / compressed | arm64 uncompressed / compressed |
|---|---|---|
| Service, before the trim | 1023 / 432 MiB | 1060 / 425 MiB |
| Service, now | 655 / 285 MiB | 686 / 278 MiB |
| LibreOffice alone, before | 1017 / 429 MiB | 1054 / 423 MiB |
| LibreOffice alone, now | 648 / 282 MiB | 680 / 276 MiB |

What was removed (checked by tracing the files opened by conversions of every accepted format, with and without notes):
- `libgl1` and its Mesa/LLVM chain (about 187 MB installed), `libicu74` (LibreOffice ships its own ICU), libxml2, libxslt and the unused X11 libraries (SM, ICE, Xt, Xrandr, dbus-glib).
- Built-in help, icon themes other than the default, dialog definitions of Writer, Calc, Draw, Math and Base, gallery, templates, wizards, Java and Base drivers, the Calc solver, extension tools and the pip/setuptools parts of the bundled Python.
- Kept on purpose: Impress dialog definitions (Impress does not start without them) and all fonts.

## Comparison with Collabora and isolation tests

Measured on a corpus of synthetic office documents (pptx, odp, docx, odt, xlsx, ods, rtf, plus heavier variants),
memory sampled from the container cgroup:

- Light documents: this service converts in 0.4-0.7s using 40-85 MiB; Collabora converts in 0.1-0.6s using about
  450-480 MiB (its idle floor alone is already around 400 MiB).
- Heavy documents (300-page docx, 150-slide pptx, 20000-row xlsx): comparable time, 120-300 MiB here against
  500-740 MiB in Collabora.
- Output: identical PDF text and page count, except documents whose source does not declare a font (default
  differs: Liberation here, Carlito in Collabora, different line wrap as a result). Collabora does not produce
  speaker notes; this service's notes are byte-identical to the current `bbb-soffice` pipeline.

A jailed job cannot read another job's files by path, cannot open a TCP connection (local or to another host),
cannot signal another job or the service, and cannot reach another job's abstract Unix socket. A macro in a
document does not run and an external link (image or section, local or remote) is not followed, through the same
`--convert-to pdf` path a real request takes - true for this service and for Collabora. One kernel-level gap: on
a kernel older than Landlock ABI 9, a jailed job can still connect to another job's Unix socket by pathname (not
by abstract name); a newer kernel closes this without any code change.

Not done yet: packaging this for the server (the `bbb-libreoffice` scripts are unchanged), and a deeper
filesystem-isolation comparison against today's setup.
