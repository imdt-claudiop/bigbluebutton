package main

import (
	"fmt"
	"unsafe"

	"golang.org/x/sys/unix"
)

// A seccomp filter that closes the ways a process has to signal another one, so a document that runs
// code cannot stop or disturb a neighbour job (the jobs share a user). kill and tgkill stay allowed for
// the process itself, which LibreOffice and its runtime use (abort, raise, pthread_kill); tkill,
// pidfd_send_signal, rt_sigqueueinfo and rt_tgsigqueueinfo, and kill or tgkill aimed at any other
// process, fail with EPERM. Stopping LibreOffice is the service's job, from outside the jail.
//
// The syscall numbers are in the file of each architecture.

const (
	bpfLD  = 0x20 // ld word [abs]
	bpfJEQ = 0x15 // jeq k
	bpfJGE = 0x35 // jge k
	bpfRET = 0x06 // ret k

	retKillProcess = 0x80000000
	retAllow       = 0x7fff0000
	retEperm       = 0x00050000 | uint32(unix.EPERM)

	dataNr   = 0
	dataArch = 4
	dataArg0 = 16 // the low 32 bits of the first argument; both supported architectures are little endian
)

type sockFilter struct {
	Code uint16
	Jt   uint8
	Jf   uint8
	K    uint32
}

type sockFprog struct {
	Len    uint16
	_      [6]byte
	Filter *sockFilter
}

// op is one instruction with symbolic jump targets, resolved by assemble
type op struct {
	label  string // the name other instructions jump to
	code   uint16
	k      uint32
	jt, jf string
}

func assemble(ops []op) ([]sockFilter, error) {
	at := map[string]int{}
	for i, o := range ops {
		if o.label != "" {
			at[o.label] = i
		}
	}
	out := make([]sockFilter, len(ops))
	for i, o := range ops {
		out[i] = sockFilter{Code: o.code, K: o.k}
		for _, j := range []struct {
			name string
			dst  *uint8
		}{{o.jt, &out[i].Jt}, {o.jf, &out[i].Jf}} {
			if j.name == "" {
				continue
			}
			target, ok := at[j.name]
			if !ok || target <= i || target-i-1 > 255 {
				return nil, fmt.Errorf("filter: bad jump from %d to %q", i, j.name)
			}
			*j.dst = uint8(target - i - 1)
		}
	}
	return out, nil
}

func signalFilterOps(pid uint32) []op {
	ops := []op{
		{code: bpfLD, k: dataArch},
		{code: bpfJEQ, k: auditArch, jt: "arch", jf: "kill"},
		{label: "kill", code: bpfRET, k: retKillProcess},
		{label: "arch", code: bpfLD, k: dataNr},
	}
	ops = append(ops, archGuard...)
	ops = append(ops,
		op{code: bpfJEQ, k: sysKill, jt: "own", jf: ""},
		op{code: bpfJEQ, k: sysTgkill, jt: "own", jf: ""},
	)
	for _, nr := range []uint32{sysTkill, sysRtSigqueueinfo, sysRtTgsigqueueinfo, sysPidfdSendSignal} {
		ops = append(ops, op{code: bpfJEQ, k: nr, jt: "eperm", jf: ""})
	}
	ops = append(ops,
		op{code: bpfRET, k: retAllow},
		op{label: "eperm", code: bpfRET, k: retEperm},
		op{label: "own", code: bpfLD, k: dataArg0},
		op{code: bpfJEQ, k: pid, jt: "allow", jf: "eperm2"},
		op{label: "allow", code: bpfRET, k: retAllow},
		op{label: "eperm2", code: bpfRET, k: retEperm},
		op{label: "kill2", code: bpfRET, k: retKillProcess},
	)
	return ops
}

// signalFilter installs the filter on the calling thread, which must stay the one that executes the program
func signalFilter(pid int) error {
	prog, err := assemble(signalFilterOps(uint32(pid)))
	if err != nil {
		return err
	}
	fprog := sockFprog{Len: uint16(len(prog)), Filter: &prog[0]}
	_, _, errno := unix.Syscall(unix.SYS_SECCOMP, 1 /* SECCOMP_SET_MODE_FILTER */, 0, uintptr(unsafe.Pointer(&fprog)))
	if errno != 0 {
		return errno
	}
	return nil
}
