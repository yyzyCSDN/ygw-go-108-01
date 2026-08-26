package record

import (
	"fmt"

	"github.com/cespare/xxhash/v2"
)

func HashEntry(entry Entry) uint64 {
	line := fmt.Sprintf("%s|%s|%s|%s", entry.At.UTC().Format("2006-01-02T15:04:05.000Z"), entry.EngineID, entry.Kind, entry.Message)
	return xxhash.Sum64String(line)
}

func Serialize(entry Entry) string {
	return fmt.Sprintf("%d|%s|%s|%s|%s", entry.Hash, entry.At.UTC().Format("2006-01-02T15:04:05.000Z"), entry.EngineID, entry.Kind, entry.Message)
}
