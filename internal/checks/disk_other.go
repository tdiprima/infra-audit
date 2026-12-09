//go:build !(linux || darwin || freebsd)

package checks

import "errors"

func diskUsagePercent(string) (float64, error) {
	return 0, errors.New("not supported on " + systemName())
}
