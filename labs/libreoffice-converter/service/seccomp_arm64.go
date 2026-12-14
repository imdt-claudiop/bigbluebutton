package main

const (
	auditArch           = 0xc00000b7 // AUDIT_ARCH_AARCH64
	sysKill             = 129
	sysTkill            = 130
	sysTgkill           = 131
	sysRtSigqueueinfo   = 138
	sysRtTgsigqueueinfo = 240
	sysPidfdSendSignal  = 424
)

var archGuard []op
