// Office document conversion for bbb-web over a Unix socket.
//
// POST / with the document as the body, and the headers
//
//	Conversion-Timeout  seconds the conversion may take (1-997)
//	Notes-Deadline      optional; when set, the speaker notes are read too, and reading them stops
//	                    after this many seconds (1-499), keeping the PDF
//
// answers 200 with a tar holding file.pdf and, when the notes were complete, speakernotes/ (slide-N.txt,
// slide-N.json, slide-N.title.txt and the .complete marker), as the scripts of bbb-libreoffice write them.
// One LibreOffice process per document, at most MAX_CONVERSIONS at once (503 beyond that).
package main

import (
	"archive/tar"
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"log"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"time"
)

type config struct {
	socket          string
	maxConversions  int
	maxBytes        int64
	programDir      string
	notesScript     string
	workDir         string
	profileTemplate string
	noJail          bool // tests only: run the programs without the jail
}

func getenv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func loadConfig() config {
	max, err := strconv.Atoi(getenv("MAX_CONVERSIONS", "4"))
	if err != nil || max < 1 {
		log.Fatalf("MAX_CONVERSIONS must be a positive number")
	}
	maxMB, err := strconv.ParseInt(getenv("MAX_DOCUMENT_MB", "512"), 10, 64)
	if err != nil || maxMB < 1 {
		log.Fatalf("MAX_DOCUMENT_MB must be a positive number")
	}
	return config{
		socket:          getenv("SOCKET", "/run/office-conversion/conversion.sock"),
		maxConversions:  max,
		maxBytes:        maxMB << 20,
		programDir:      getenv("LIBREOFFICE_PROGRAM_DIR", "/opt/libreoffice26.8/program"),
		notesScript:     getenv("NOTES_SCRIPT", "/opt/bbb-speaker-notes/speaker-notes.py"),
		workDir:         getenv("WORK_DIR", "/tmp"),
		profileTemplate: getenv("PROFILE_TEMPLATE", "/opt/libreoffice-profile"),
	}
}

type server struct {
	cfg  config
	slot chan struct{}
}

func main() {
	if len(os.Args) > 1 && os.Args[1] == "jail" {
		os.Exit(runJail(os.Args[2:]))
	}
	cfg := loadConfig()
	if len(os.Args) > 1 && os.Args[1] == "healthcheck" {
		os.Exit(healthcheck(cfg))
	}
	_ = os.Remove(cfg.socket)
	listener, err := net.Listen("unix", cfg.socket)
	if err != nil {
		log.Fatal(err)
	}
	// only the user of the service and of web (uid 998) reach it; the volume is 0700 as well
	if err := os.Chmod(cfg.socket, 0o600); err != nil {
		log.Fatal(err)
	}
	s := &server{cfg: cfg, slot: make(chan struct{}, cfg.maxConversions)}
	mux := http.NewServeMux()
	mux.HandleFunc("POST /", s.convert)
	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) { fmt.Fprintln(w, "ok") })
	abi := landlockABI()
	log.Printf("landlock abi %d, not enforced on this kernel: %s", abi, describeMissing(abi))
	log.Printf("listening on %s, up to %d conversions at once", cfg.socket, cfg.maxConversions)
	log.Fatal((&http.Server{Handler: mux, ReadHeaderTimeout: 10 * time.Second}).Serve(listener))
}

func healthcheck(cfg config) int {
	client := &http.Client{
		Timeout: 3 * time.Second,
		Transport: &http.Transport{DialContext: func(ctx context.Context, _, _ string) (net.Conn, error) {
			return (&net.Dialer{}).DialContext(ctx, "unix", cfg.socket)
		}},
	}
	resp, err := client.Get("http://conversion/health")
	if err != nil || resp.StatusCode != http.StatusOK {
		return 1
	}
	return 0
}

func headerSeconds(r *http.Request, name string, max int) (int, bool, error) {
	v := r.Header.Get(name)
	if v == "" {
		return 0, false, nil
	}
	n, err := strconv.Atoi(v)
	if err != nil || n < 1 || n > max {
		return 0, true, fmt.Errorf("%s must be a number from 1 to %d", name, max)
	}
	return n, true, nil
}

func (s *server) convert(w http.ResponseWriter, r *http.Request) {
	budget, _, err := headerSeconds(r, "Conversion-Timeout", 997)
	if err != nil || budget == 0 {
		http.Error(w, "Conversion-Timeout must be a number from 1 to 997", http.StatusBadRequest)
		return
	}
	notesDeadline, withNotes, err := headerSeconds(r, "Notes-Deadline", 499)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	if r.ContentLength <= 0 {
		http.Error(w, "the document needs a Content-Length", http.StatusBadRequest)
		return
	}
	if r.ContentLength > s.cfg.maxBytes {
		http.Error(w, "document too large", http.StatusRequestEntityTooLarge)
		return
	}
	select {
	case s.slot <- struct{}{}:
		defer func() { <-s.slot }()
	default:
		http.Error(w, "too many conversions at once", http.StatusServiceUnavailable)
		return
	}

	started := time.Now()
	job, err := os.MkdirTemp(s.cfg.workDir, "job-")
	if err != nil {
		http.Error(w, "no job directory", http.StatusInternalServerError)
		return
	}
	defer os.RemoveAll(job)
	defer sweepPipes()
	id := filepath.Base(job)
	if err := s.prepareProfile(job); err != nil {
		log.Printf("%s: preparing the profile failed: %v", id, err)
		http.Error(w, "no job directory", http.StatusInternalServerError)
		return
	}

	input := filepath.Join(job, "file")
	if err := saveBody(input, r.Body, r.ContentLength); err != nil {
		log.Printf("%s: receiving the document failed: %v", id, err)
		http.Error(w, "receiving the document failed", http.StatusBadRequest)
		return
	}

	deadline := started.Add(time.Duration(budget) * time.Second)
	status, notesRun := s.run(job, id, input, deadline, withNotes, notesDeadline)
	pdf := filepath.Join(job, "file.pdf")
	if st, err := os.Stat(pdf); err != nil || st.Size() == 0 {
		code := http.StatusInternalServerError
		if status == "timeout" {
			code = http.StatusGatewayTimeout
		}
		log.Printf("%s: no PDF (%s) after %s", id, status, time.Since(started).Round(time.Millisecond))
		http.Error(w, "conversion failed: "+status, code)
		return
	}
	notes := ""
	if _, err := os.Stat(filepath.Join(job, "speakernotes", ".complete")); err == nil {
		notes = "with notes"
	}
	log.Printf("%s: ok in %s (%s%s)", id, time.Since(started).Round(time.Millisecond), map[bool]string{true: "notes run", false: "plain run"}[notesRun], map[bool]string{true: ", " + notes, false: ""}[notes != ""])
	w.Header().Set("Content-Type", "application/x-tar")
	w.WriteHeader(http.StatusOK)
	if err := writeResult(w, job); err != nil {
		log.Printf("%s: sending the result failed: %v", id, err)
	}
}

func saveBody(path string, body io.Reader, length int64) error {
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if err != nil {
		return err
	}
	n, err := io.Copy(f, io.LimitReader(body, length))
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	if err == nil && n != length {
		err = io.ErrUnexpectedEOF
	}
	return err
}

// run converts the document in job: with the notes, in one LibreOffice run that also writes the PDF,
// like convert-local.sh; when that run leaves no PDF and there is time, with the plain conversion.
// It returns the last outcome ("ok", "timeout", "failed") and whether the notes run was the one that wrote the PDF.
func (s *server) run(job, id, input string, deadline time.Time, withNotes bool, notesDeadline int) (string, bool) {
	pdf := filepath.Join(job, "file.pdf")
	if withNotes {
		status := s.notesRun(job, id, input, deadline, notesDeadline)
		if _, err := os.Stat(pdf); err == nil {
			return status, true
		}
		_ = os.RemoveAll(filepath.Join(job, "speakernotes"))
		// the plain conversion needs the time a conversion without notes would have had
		if time.Until(deadline) < 12*time.Second {
			return "timeout", false
		}
		log.Printf("%s: the notes run left no PDF (%s); converting without notes", id, status)
	}
	return s.plainRun(job, id, input, deadline), false
}

// profile settings for documents nobody vouches for: no macro runs, no active content, and links to
// other files or sites are not updated. The jail does not rely on these (it also has no network and
// reads nothing outside LibreOffice and the job), they keep LibreOffice from trying.
const profileSettings = `<?xml version="1.0" encoding="UTF-8"?>
<oor:items xmlns:oor="http://openoffice.org/2001/registry" xmlns:xs="http://www.w3.org/2001/XMLSchema" xmlns:xsi="http://www.w3.org/2001/XMLSchema-instance">
<item oor:path="/org.openoffice.Office.Common/Security/Scripting"><prop oor:name="MacroSecurityLevel" oor:op="fuse"><value>3</value></prop></item>
<item oor:path="/org.openoffice.Office.Common/Security/Scripting"><prop oor:name="DisableMacrosExecution" oor:op="fuse"><value>true</value></prop></item>
<item oor:path="/org.openoffice.Office.Common/Security/Scripting"><prop oor:name="DisableActiveContent" oor:op="fuse"><value>true</value></prop></item>
<item oor:path="/org.openoffice.Office.Common/Security/Scripting"><prop oor:name="BlockUntrustedRefererLinks" oor:op="fuse"><value>true</value></prop></item>
<item oor:path="/org.openoffice.Office.Common/Security/Scripting"><prop oor:name="OfficeBasic" oor:op="fuse"><value>0</value></prop></item>
<item oor:path="/org.openoffice.Office.Calc/Content/Update"><prop oor:name="Link" oor:op="fuse"><value>2</value></prop></item>
<item oor:path="/org.openoffice.Office.Writer/Content/Update"><prop oor:name="Link" oor:op="fuse"><value>2</value></prop></item>
<item oor:path="/org.openoffice.Office.Common/Misc"><prop oor:name="UseOpenCL" oor:op="fuse"><value>false</value></prop></item>
</oor:items>
`

// prepareProfile makes the user profile of the job: a copy of the profile LibreOffice made when the
// image was built (a profile that does not exist yet makes it exit and ask to be started again), with the
// settings above
func (s *server) prepareProfile(job string) error {
	dest := filepath.Join(job, "profile")
	err := filepath.WalkDir(s.cfg.profileTemplate, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(s.cfg.profileTemplate, path)
		target := filepath.Join(dest, rel)
		switch {
		case d.IsDir():
			return os.MkdirAll(target, 0o700)
		case d.Type().IsRegular():
			data, err := os.ReadFile(path)
			if err != nil {
				return err
			}
			return os.WriteFile(target, data, 0o600)
		}
		return nil
	})
	if err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(dest, "user", "registrymodifications.xcu"), []byte(profileSettings), 0o600)
}

func (s *server) soffice(job string, args ...string) []string {
	return append([]string{
		"-env:UserInstallation=file://" + filepath.Join(job, "profile"),
		"--headless", "--nologo", "--norestore", "--nodefault",
	}, args...)
}

// env is what a program of LibreOffice gets, which the launcher scripts (soffice, python) would set
func (s *server) env(job, name string) []string {
	prog := s.cfg.programDir
	env := []string{
		"PATH=/usr/bin:/bin", "HOME=" + job, "TMPDIR=" + job, "XDG_CACHE_HOME=" + filepath.Join(job, "cache"),
		"LIBREOFFICE_INSTALL_DIR=" + filepath.Dir(prog),
		"UNO_PATH=" + prog, "URE_BOOTSTRAP=vnd.sun.star.pathname:" + filepath.Join(prog, "fundamentalrc"),
	}
	switch name {
	case "soffice.bin":
		env = append(env, "SAL_ENABLE_FILE_LOCKING=1")
	case "python.bin":
		home := prog
		if m, _ := filepath.Glob(filepath.Join(prog, "python-core-*")); len(m) > 0 {
			home = m[0]
		}
		env = append(env, "PYTHONHOME="+home, "PYTHONDONTWRITEBYTECODE=1",
			"PYTHONPATH="+strings.Join([]string{prog, filepath.Join(home, "lib"), filepath.Join(home, "lib/lib-dynload"), filepath.Join(home, "lib/site-packages")}, ":"))
	}
	for _, k := range []string{"JOB_MEMORY_MB", "JOB_FILE_MB", "JOB_PROCESSES", "REQUIRE_LANDLOCK"} {
		if v := os.Getenv(k); v != "" {
			env = append(env, k+"="+v)
		}
	}
	return env
}

// logWriter sends what a command prints to the service log
type logWriter struct{ prefix string }

func (l logWriter) Write(p []byte) (int, error) {
	for _, line := range strings.Split(strings.TrimRight(string(p), "\n"), "\n") {
		if line != "" {
			log.Printf("%s: %s", l.prefix, line)
		}
	}
	return len(p), nil
}

// start runs a program of LibreOffice inside the jail (this binary again, see jail.go), in a process
// group of its own that is killed as a whole when the context ends. pipe is the IPC pipe the program
// may connect to, or "-".
func (s *server) start(ctx context.Context, job, pipe, name string, args ...string) *exec.Cmd {
	self, err := os.Executable()
	if err != nil {
		self = "/proc/self/exe"
	}
	// the CPU the job may use: the time it has left, and a few seconds to start and stop
	cpu := 10
	if dl, ok := ctx.Deadline(); ok {
		cpu = int(time.Until(dl).Seconds()) + 5
	}
	prog := filepath.Join(s.cfg.programDir, name)
	cmd := exec.CommandContext(ctx, self, append([]string{"jail", job, strconv.Itoa(cpu), pipe, prog}, args...)...)
	if s.cfg.noJail {
		cmd = exec.CommandContext(ctx, prog, args...)
	}
	cmd.Stdout = logWriter{filepath.Base(job) + " " + name}
	cmd.Stderr = cmd.Stdout
	cmd.Dir = job
	cmd.Env = s.env(job, name)
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	cmd.Cancel = func() error { return syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL) }
	cmd.WaitDelay = time.Second
	return cmd
}

func (s *server) plainRun(job, id, input string, deadline time.Time) string {
	ctx, cancel := context.WithDeadline(context.Background(), deadline)
	defer cancel()
	cmd := s.start(ctx, job, "-", "soffice.bin", s.soffice(job, "--convert-to", "pdf", "--outdir", job, input)...)
	return outcome(ctx, id, cmd.Run())
}

func pipePath(name string) string {
	return fmt.Sprintf("%s/OSL_PIPE_%d_%s", pipeDir, os.Getuid(), name)
}

func (s *server) notesRun(job, id, input string, deadline time.Time, notesDeadline int) string {
	ctx, cancel := context.WithDeadline(context.Background(), deadline)
	defer cancel()
	pipe := "bbb-" + id
	path := pipePath(pipe)
	office := s.start(ctx, job, "-", "soffice.bin", s.soffice(job, "--invisible", "--accept=pipe,name="+pipe+";urp;")...)
	if err := office.Start(); err != nil {
		return outcome(ctx, id, err)
	}
	exited := make(chan error, 1)
	go func() { exited <- office.Wait() }()
	status, officeDone := "ok", false
	// the interpreter's jail names the pipe it may connect to, so it can start once the pipe is there
wait:
	for {
		if _, err := os.Stat(path); err == nil {
			break
		}
		select {
		case err := <-exited:
			officeDone = true
			if status = outcome(ctx, id, err); status == "ok" {
				status = "failed"
			}
			break wait
		case <-ctx.Done():
			status = "timeout"
			break wait
		case <-time.After(50 * time.Millisecond):
		}
	}
	if status == "ok" {
		notes := s.start(ctx, job, path, "python.bin", s.cfg.notesScript, pipe, input, strconv.Itoa(notesDeadline))
		status = outcome(ctx, id, notes.Run())
	}
	// the service stops LibreOffice from outside: nothing inside the conversion signals a process
	if !officeDone {
		_ = syscall.Kill(-office.Process.Pid, syscall.SIGTERM)
		select {
		case <-exited:
		case <-time.After(5 * time.Second):
			_ = syscall.Kill(-office.Process.Pid, syscall.SIGKILL)
			<-exited
		}
	}
	return status
}

// sweepPipes removes the pipes of LibreOffice processes that are gone. LibreOffice makes them in /tmp,
// where the jail lets it make sockets but not delete files (that would reach other jobs' files).
func sweepPipes() {
	listening := map[string]bool{}
	if data, err := os.ReadFile("/proc/net/unix"); err == nil {
		for _, line := range strings.Split(string(data), "\n") {
			if f := strings.Fields(line); len(f) >= 8 {
				listening[f[7]] = true
			}
		}
	}
	files, _ := filepath.Glob(pipePath("*"))
	for _, f := range files {
		if st, err := os.Lstat(f); err == nil && st.Mode()&os.ModeSocket != 0 && !listening[f] && time.Since(st.ModTime()) > 5*time.Second {
			_ = os.Remove(f)
		}
	}
}

func outcome(ctx context.Context, id string, err error) string {
	switch {
	case errors.Is(ctx.Err(), context.DeadlineExceeded):
		return "timeout"
	case err != nil:
		log.Printf("%s: %v", id, err)
		return "failed"
	}
	return "ok"
}

// writeResult sends file.pdf, then the speakernotes directory when its .complete marker is there
func writeResult(w io.Writer, job string) error {
	tw := tar.NewWriter(w)
	if err := addFile(tw, job, "file.pdf"); err != nil {
		return err
	}
	notes := filepath.Join(job, "speakernotes")
	if _, err := os.Stat(filepath.Join(notes, ".complete")); err == nil {
		entries, err := os.ReadDir(notes)
		if err != nil {
			return err
		}
		if err := tw.WriteHeader(&tar.Header{Name: "speakernotes/", Typeflag: tar.TypeDir, Mode: 0o755}); err != nil {
			return err
		}
		for _, e := range entries {
			if e.Type().IsRegular() {
				if err := addFile(tw, job, filepath.Join("speakernotes", e.Name())); err != nil {
					return err
				}
			}
		}
	}
	return tw.Close()
}

func addFile(tw *tar.Writer, root, name string) error {
	f, err := os.Open(filepath.Join(root, name))
	if err != nil {
		return err
	}
	defer f.Close()
	st, err := f.Stat()
	if err != nil {
		return err
	}
	if err := tw.WriteHeader(&tar.Header{Name: name, Mode: 0o644, Size: st.Size(), Typeflag: tar.TypeReg}); err != nil {
		return err
	}
	_, err = io.Copy(tw, f)
	return err
}
