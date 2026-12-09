// SPDX-License-Identifier: BSD-3-Clause

package process

import (
	"encoding/binary"
	"testing"

	"github.com/stretchr/testify/assert"
)

func psinfoWithStart(sec, nsec uint64) []byte {
	b := make([]byte, 416) // sizeof(psinfo_t) in the 64-bit model
	binary.NativeEndian.PutUint64(b[psinfoStartOffset:], sec)
	binary.NativeEndian.PutUint64(b[psinfoStartOffset+8:], nsec)
	return b
}

func TestPsinfoStartMillis(t *testing.T) {
	ms, ok := psinfoStartMillis(psinfoWithStart(1796792501, 640_000_000))
	assert.True(t, ok)
	assert.Equal(t, int64(1796792501640), ms)

	ms, ok = psinfoStartMillis(psinfoWithStart(1796792501, 0))
	assert.True(t, ok)
	assert.Equal(t, int64(1796792501000), ms)
}

func TestPsinfoStartMillisRejectsWhatIsNotATime(t *testing.T) {
	_, ok := psinfoStartMillis(nil)
	assert.False(t, ok, "empty")
	_, ok = psinfoStartMillis(make([]byte, 100))
	assert.False(t, ok, "too short")
	_, ok = psinfoStartMillis(psinfoWithStart(0, 0))
	assert.False(t, ok, "zero seconds")
	_, ok = psinfoStartMillis(psinfoWithStart(1796792501, 2_000_000_000))
	assert.False(t, ok, "nanoseconds out of range")
}
