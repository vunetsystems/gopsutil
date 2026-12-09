// SPDX-License-Identifier: BSD-3-Clause

package process

import "encoding/binary"

// The layout of psinfo_t, the content of /proc/<pid>/psinfo on Solaris and illumos, for the
// 64-bit data model. Only the process start time is read. It is the timestruc_t pr_start,
// after the ten 32-bit words, the address, the three size_t, the device, and the two 16-bit
// percentages (with 4 bytes of padding to the 8-byte alignment of timestruc_t):
//
//	int     pr_flag, pr_nlwp                 0
//	pid_t   pr_pid, pr_ppid, pr_pgid, pr_sid 8
//	uid_t   pr_uid, pr_euid                  24
//	gid_t   pr_gid, pr_egid                  32
//	addr    pr_addr                          40
//	size_t  pr_size, pr_rssize, pr_pad1      48
//	dev_t   pr_ttydev                        72
//	ushort  pr_pctcpu, pr_pctmem             80
//	timestruc_t pr_start                     88  (tv_sec int64, tv_nsec int64)
const (
	psinfoStartOffset = 88
	psinfoStartSize   = 16
)

// psinfoStartMillis returns the start time of the process, in milliseconds since the epoch,
// from the content of its psinfo file. It is read from the file in one piece, so it does not
// depend on when it is read, as the elapsed time that ps prints does. ok is false when the
// content is too short to hold it or does not look like a time, which is the case for the
// layout of a 32-bit process model.
func psinfoStartMillis(psinfo []byte) (millis int64, ok bool) {
	if len(psinfo) < psinfoStartOffset+psinfoStartSize {
		return 0, false
	}
	sec := int64(binary.NativeEndian.Uint64(psinfo[psinfoStartOffset:]))
	nsec := int64(binary.NativeEndian.Uint64(psinfo[psinfoStartOffset+8:]))
	if sec <= 0 || nsec < 0 || nsec >= 1_000_000_000 {
		return 0, false
	}
	return sec*1000 + nsec/1_000_000, true
}
