package auth

import (
	"fmt"
	"path/filepath"
	"sync"
	"testing"
)

// TestFileStoreConcurrentSaveAndLoad runs Saves and Loads of one credential
// file at once, as concurrent provenance processes refreshing a token do. On
// Windows a rename onto a file another goroutine is reading fails with Access
// is denied unless it is retried; every call must succeed and every Load must
// return one of the saved credentials whole.
func TestFileStoreConcurrentSaveAndLoad(t *testing.T) {
	s := FileStore{Path: filepath.Join(t.TempDir(), "d", "credentials")}
	if err := s.Save(&Credential{Server: "https://x", RefreshToken: "R0"}); err != nil {
		t.Fatal(err)
	}
	const workers, rounds = 8, 50
	var wg sync.WaitGroup
	errs := make(chan error, 2*workers*rounds)
	for w := range workers {
		wg.Add(2)
		go func() {
			defer wg.Done()
			for i := range rounds {
				if err := s.Save(&Credential{Server: "https://x", RefreshToken: fmt.Sprintf("R%d-%d", w, i)}); err != nil {
					errs <- fmt.Errorf("save: %w", err)
				}
			}
		}()
		go func() {
			defer wg.Done()
			for range rounds {
				c, _, err := s.Load()
				if err != nil {
					errs <- fmt.Errorf("load: %w", err)
				} else if c.Server != "https://x" || c.RefreshToken == "" {
					errs <- fmt.Errorf("load returned a partial credential: %+v", c)
				}
			}
		}()
	}
	wg.Wait()
	close(errs)
	for err := range errs {
		t.Error(err)
	}
}
