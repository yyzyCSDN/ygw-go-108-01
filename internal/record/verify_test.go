package record

import (
	"testing"
	"time"
)

func TestRecordHandleReleasedAfterWrite(t *testing.T) {
	rec, err := NewRecorder(t.TempDir(), nil)
	if err != nil {
		t.Fatal(err)
	}
	rec.maxFileSize = 120
	entry := Entry{At: time.Now().UTC(), EngineID: "ME1", Kind: "run", Message: "cycle"}
	for index := 0; index < 8; index++ {
		if err := rec.Append(entry); err != nil {
			t.Fatalf("append %d failed: %v", index, err)
		}
	}
	if rec.OpenCount() == 0 {
		t.Fatalf("recorder must have opened journal handles")
	}
	if rec.ClosedCount() != rec.OpenCount() {
		t.Fatalf("every opened journal handle must be released, open=%d closed=%d", rec.OpenCount(), rec.ClosedCount())
	}
	if err := rec.Close(); err != nil {
		t.Fatal(err)
	}
	if rec.ClosedCount() != rec.OpenCount() {
		t.Fatalf("close must release remaining handles, open=%d closed=%d", rec.OpenCount(), rec.ClosedCount())
	}
}
