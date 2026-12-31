//go:build !windows

package auth

import "io/fs"

// permissionsTooOpen reports whether a credential file with these permission
// bits can be read by users other than its owner: any group or other bit.
func permissionsTooOpen(perm fs.FileMode) bool {
	return perm&0o077 != 0
}
