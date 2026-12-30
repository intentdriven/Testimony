package session

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

// Publish installs staged session files in order under the caller's pipeline
// lock. Put the recording last so rollback never needs to copy or move it.
// On a later error restore earlier files in reverse order. A failed restoration
// leaves its backup in stage, so callers must never remove stage recursively.
func Publish(dir, stage string, names ...string) (err error) {
	for i, name := range names {
		src, dst := filepath.Join(stage, name), filepath.Join(dir, name)
		info, statErr := CheckOutput(dst)
		if statErr != nil {
			return statErr
		}
		if info != nil {
			if err := os.Chmod(src, info.Mode().Perm()); err != nil {
				return err
			}
		}
		if i == len(names)-1 {
			return os.Rename(src, dst)
		}

		backup := filepath.Join(stage, "prior-"+name)
		moved := false
		if info != nil {
			// A hard link keeps the old name readable until replacement. On
			// filesystems without links, move it aside for the rename instead.
			if err := os.Link(dst, backup); err != nil {
				if err := os.Rename(dst, backup); err != nil {
					return err
				}
				moved = true
			}
		}
		installed := false
		defer func() {
			if err == nil || (!installed && !moved) {
				if info != nil {
					os.Remove(backup)
				}
				return
			}
			var restoreErr error
			if info == nil {
				restoreErr = os.Remove(dst)
			} else {
				restoreErr = os.Rename(backup, dst)
			}
			if restoreErr != nil {
				err = errors.Join(err, fmt.Errorf("restore %s: %w", name, restoreErr))
			}
		}()
		if err := os.Rename(src, dst); err != nil {
			return err
		}
		installed = true
	}
	return nil
}
