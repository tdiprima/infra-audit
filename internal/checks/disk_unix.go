//go:build linux || darwin || freebsd

package checks

import (
	"errors"
	"syscall"
)

// diskUsagePercent returns the used share of the filesystem at path,
// computed like Python's shutil.disk_usage: (blocks - free) / blocks.
func diskUsagePercent(path string) (float64, error) {
	var st syscall.Statfs_t
	if err := syscall.Statfs(path, &st); err != nil {
		return 0, err
	}
	if st.Blocks == 0 {
		return 0, errors.New("filesystem reports zero size")
	}
	return float64(st.Blocks-st.Bfree) / float64(st.Blocks) * 100, nil
}
