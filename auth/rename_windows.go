//go:build windows

package auth

import (
	"errors"
	"os"
	"syscall"
	"time"
)

// Windows refuses to replace, and sometimes to open, a file that another
// process has open without FILE_SHARE_DELETE, which Go never asks for: the
// call fails with ERROR_ACCESS_DENIED or ERROR_SHARING_VIOLATION. A concurrent
// Load or Save of the credential file holds it only for a moment, so both
// errors are retried with backoff for a short while before they are returned.
const (
	errorAccessDenied     syscall.Errno = 5
	errorSharingViolation syscall.Errno = 32
	fileRetryFor                        = 2 * time.Second
)

func transientFileError(err error) bool {
	var errno syscall.Errno
	return errors.As(err, &errno) && (errno == errorAccessDenied || errno == errorSharingViolation)
}

func retryFileOp(op func() error) error {
	deadline := time.Now().Add(fileRetryFor)
	delay := time.Millisecond
	for {
		err := op()
		if err == nil || !transientFileError(err) || time.Now().After(deadline) {
			return err
		}
		time.Sleep(delay)
		if delay < 64*time.Millisecond {
			delay *= 2
		}
	}
}

// renameFile is os.Rename, retried while another process holds the target.
func renameFile(from, to string) error {
	return retryFileOp(func() error { return os.Rename(from, to) })
}

// readFile is os.ReadFile, retried while another process holds the file.
func readFile(path string) ([]byte, error) {
	var data []byte
	err := retryFileOp(func() error {
		var err error
		data, err = os.ReadFile(path)
		return err
	})
	return data, err
}
