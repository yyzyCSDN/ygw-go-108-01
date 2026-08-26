package record

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"time"
)

var ErrRotate = errors.New("journal rotation failed")

func (r *Recorder) tryRotate() error {
	if r.currentSize < r.maxFileSize {
		return nil
	}
	old := r.journalPath()
	if r.file != nil {
		_ = r.file.Close()
		r.closedCount++
		r.file = nil
	}
	rotated := filepath.Join(r.dir, "journal-"+time.Now().UTC().Format("20060102T150405.000Z")+".log")
	if err := os.Rename(old, rotated); err != nil {
		if os.IsNotExist(err) {
			r.currentSize = 0
			return nil
		}
		return fmt.Errorf("%w: %v", ErrRotate, err)
	}
	r.currentSize = 0
	return nil
}

func (r *Recorder) journalPath() string {
	return filepath.Join(r.dir, "journal.log")
}

func (r *Recorder) recordLine(entry Entry) string {
	return Serialize(entry) + "\n"
}
