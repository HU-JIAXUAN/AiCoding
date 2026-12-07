//go:build !unix && !windows

package kit

import "errors"

func lockArchivePublication(out string) (func(), error) {
	return nil, errors.ErrUnsupported
}
