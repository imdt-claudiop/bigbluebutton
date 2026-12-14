// The jail: before LibreOffice (or the notes interpreter) starts, the service runs itself again as
//
//	converter jail <job dir> <cpu seconds> <pipe | -> <program> [args...]
//
// which closes the process in with Landlock, a seccomp signal filter and resource limits, and then
// replaces itself with the program. Nothing here needs a capability. Whatever the kernel cannot enforce
// is named in the line the jail prints (it ends up in the job's log lines); the rest stays on.
package main

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"syscall"

	"github.com/landlock-lsm/go-landlock/landlock"
	"golang.org/x/sys/unix"
)

// Landlock file system rights, in the order of the kernel ABI
const (
	fsExecute landlock.AccessFSSet = 1 << iota
	fsWriteFile
	fsReadFile
	fsReadDir
	fsRemoveDir
	fsRemoveFile
	fsMakeChar
	fsMakeDir
	fsMakeReg
	fsMakeSock
	fsMakeFifo
	fsMakeBlock
	fsMakeSym
	fsRefer
	fsTruncate
	fsIoctlDev
	fsResolveUnix
)

const (
	fsRead  = fsReadFile | fsReadDir
	fsOwn   = fsRead | fsWriteFile | fsRemoveDir | fsRemoveFile | fsMakeDir | fsMakeReg | fsMakeSym | fsRefer | fsTruncate
	maxABI  = 11
	pipeDir = "/tmp"
)

// what the jail may read: LibreOffice and its libraries, fonts, and the few system files it asks for
// (found by tracing the conversions of every supported format)
var readDirs = []string{
	"/usr/lib", "/usr/share/fonts", "/usr/share/fontconfig", "/usr/local/share/fonts", "/usr/share/zoneinfo",
	"/etc/fonts", "/etc/gnutls", "/var/cache/fontconfig", "/sys/devices/system/cpu", "/proc/self",
	"/opt/bbb-speaker-notes",
}
var readFiles = []string{
	"/etc/passwd", "/etc/nsswitch.conf", "/etc/ld.so.cache", "/etc/localtime", "/dev/urandom",
	"/proc/meminfo", "/proc/cpuinfo", "/proc/filesystems", "/proc/sys/vm/overcommit_memory",
}

// landlockABI is what the kernel reports; 0 when Landlock is off or not built in
func landlockABI() int {
	// landlock_create_ruleset(NULL, 0, LANDLOCK_CREATE_RULESET_VERSION)
	v, _, errno := unix.Syscall(unix.SYS_LANDLOCK_CREATE_RULESET, 0, 0, 1)
	if errno != 0 {
		return 0
	}
	return int(v)
}

// missingBarriers names what an ABI cannot enforce, among the rights the jail asks for
func missingBarriers(abi int) []string {
	var m []string
	add := func(minABI int, names ...string) {
		if abi < minABI {
			m = append(m, names...)
		}
	}
	if abi == 0 {
		return []string{"landlock (all of it)"}
	}
	add(2, "fs-refer")
	add(3, "fs-truncate")
	add(4, "tcp-bind-connect")
	add(5, "fs-ioctl-dev")
	add(6, "scope-abstract-unix-socket", "scope-signal")
	add(9, "fs-resolve-unix")
	add(10, "udp-bind-connect")
	return m
}

// describeMissing is the text for logs: what the kernel of this ABI cannot enforce
func describeMissing(abi int) string {
	if m := missingBarriers(abi); len(m) > 0 {
		return strings.Join(m, ",")
	}
	return "none"
}

func ruleList(abi int, job, pipe string) []landlock.Rule {
	rules := []landlock.Rule{
		landlock.PathAccess(fsRead|fsExecute, getenv("LIBREOFFICE_INSTALL_DIR", "/opt/libreoffice26.8")),
		landlock.PathAccess(fsOwn, job).WithRefer(),
		landlock.PathAccess(fsRead, readDirs...).IgnoreIfMissing(),
		// executing a program also needs the right to execute its dynamic loader
		landlock.PathAccess(fsReadFile|fsExecute, "/usr/lib/x86_64-linux-gnu/ld-linux-x86-64.so.2", "/usr/lib/aarch64-linux-gnu/ld-linux-aarch64.so.1").IgnoreIfMissing(),
		landlock.ROFiles(readFiles...).IgnoreIfMissing(),
		landlock.RWFiles("/dev/null"),
		// LibreOffice makes its IPC pipe in /tmp; it can make sockets there and nothing else
		landlock.PathAccess(fsMakeSock, pipeDir),
	}
	if pipe != "-" {
		// the notes interpreter connects to the pipe LibreOffice made, and to no other socket
		rules = append(rules, landlock.PathAccess(fsReadFile|fsWriteFile, pipe).WithResolveUnix())
	}
	return rules
}

func runJail(args []string) int {
	if len(args) < 4 {
		fmt.Fprintln(os.Stderr, "jail: usage: jail <job dir> <cpu seconds> <pipe|-> <program> [args...]")
		return 2
	}
	job, cpuArg, pipe, prog, progArgs := args[0], args[1], args[2], args[3], args[4:]
	cpu, err := strconv.ParseUint(cpuArg, 10, 32)
	if err != nil {
		fmt.Fprintf(os.Stderr, "jail: bad cpu seconds %q\n", cpuArg)
		return 2
	}
	// the thread that sets the filter is the one that executes the program
	runtime.LockOSThread()

	abi := landlockABI()
	if abi == 0 && os.Getenv("REQUIRE_LANDLOCK") == "1" {
		fmt.Fprintln(os.Stderr, "jail: REQUIRE_LANDLOCK is set and the kernel has no Landlock: not starting")
		return 1
	}
	cfg := landlock.V11.BestEffort()
	if err := cfg.Restrict(ruleList(abi, job, pipe)...); err != nil {
		fmt.Fprintf(os.Stderr, "jail: landlock failed: %v\n", err)
		return 1
	}

	limits, err := applyLimits(uint64(cpu))
	if err != nil {
		fmt.Fprintf(os.Stderr, "jail: limits failed: %v\n", err)
		return 1
	}
	if err := unix.Prctl(unix.PR_SET_NO_NEW_PRIVS, 1, 0, 0, 0); err != nil {
		fmt.Fprintf(os.Stderr, "jail: no_new_privs failed: %v\n", err)
		return 1
	}
	if err := signalFilter(os.Getpid()); err != nil {
		fmt.Fprintf(os.Stderr, "jail: seccomp failed: %v\n", err)
		return 1
	}
	fmt.Fprintf(os.Stderr, "jail: %s: landlock abi=%d not enforced: %s; seccomp signal filter on; %s\n", filepath.Base(prog), abi, describeMissing(abi), limits)
	argv := append([]string{prog}, progArgs...)
	err = syscall.Exec(prog, argv, os.Environ())
	fmt.Fprintf(os.Stderr, "jail: exec %s: %v\n", prog, err)
	return 1
}

// applyLimits sets the resource limits of the job. Memory is the address space, which is what a
// document that grows without bound runs into first; NPROC counts all processes and threads of the
// user, so it is a ceiling for the whole service (the container's pids limit is the per-container one).
func applyLimits(cpu uint64) (string, error) {
	memMB := envNumber("JOB_MEMORY_MB", 3072)
	fileMB := envNumber("JOB_FILE_MB", 1024)
	procs := envNumber("JOB_PROCESSES", 128)
	set := func(res int, v uint64) error {
		return unix.Setrlimit(res, &unix.Rlimit{Cur: v, Max: v})
	}
	for _, l := range []struct {
		res int
		v   uint64
	}{
		{unix.RLIMIT_AS, memMB << 20},
		{unix.RLIMIT_CPU, cpu},
		{unix.RLIMIT_FSIZE, fileMB << 20},
		{unix.RLIMIT_NPROC, procs},
		{unix.RLIMIT_NOFILE, 4096},
		{unix.RLIMIT_CORE, 0},
	} {
		if err := set(l.res, l.v); err != nil {
			return "", err
		}
	}
	return fmt.Sprintf("rlimit as=%dMiB cpu=%ds fsize=%dMiB nproc=%d", memMB, cpu, fileMB, procs), nil
}

func envNumber(key string, fallback uint64) uint64 {
	if v, err := strconv.ParseUint(os.Getenv(key), 10, 32); err == nil && v > 0 {
		return v
	}
	return fallback
}
