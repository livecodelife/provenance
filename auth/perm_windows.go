//go:build windows

package auth

import "io/fs"

// permissionsTooOpen never reports a credential file as too open on Windows.
// Go reports 0666 (0444 when read-only) for every file there: the Unix bits are
// synthesized from the read-only attribute and say nothing about who may read
// the file, which Windows decides by ACL. The file lives under the user's own
// profile, whose ACL already keeps other users out.
func permissionsTooOpen(fs.FileMode) bool {
	return false
}
