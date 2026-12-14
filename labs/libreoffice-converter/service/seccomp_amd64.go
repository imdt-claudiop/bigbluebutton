package main

const (
	auditArch           = 0xc000003e // AUDIT_ARCH_X86_64
	sysKill             = 62
	sysTkill            = 200
	sysTgkill           = 234
	sysRtSigqueueinfo   = 129
	sysRtTgsigqueueinfo = 297
	sysPidfdSendSignal  = 424
)

// the x32 system calls (numbers from 0x40000000) are another way in to the same calls
var archGuard = []op{{code: bpfJGE, k: 0x40000000, jt: "kill2", jf: ""}}
