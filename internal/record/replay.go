package record

import (
	"bufio"
	"os"
	"strconv"
	"strings"
	"time"
)

func (r *Recorder) Replay() ([]Entry, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	file, err := os.Open(r.journalPath())
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}
	defer file.Close()
	entries := make([]Entry, 0, 16)
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		entry, ok := parseLine(scanner.Text())
		if !ok {
			continue
		}
		entries = append(entries, entry)
	}
	if err := scanner.Err(); err != nil {
		return nil, err
	}
	for _, entry := range entries {
		r.appendTail(entry)
	}
	return entries, nil
}

func parseLine(line string) (Entry, bool) {
	parts := strings.SplitN(line, "|", 5)
	if len(parts) != 5 {
		return Entry{}, false
	}
	hash, err := strconv.ParseUint(parts[0], 10, 64)
	if err != nil {
		return Entry{}, false
	}
	at, err := time.Parse("2006-01-02T15:04:05.000Z", parts[1])
	if err != nil {
		return Entry{}, false
	}
	return Entry{
		Hash:     hash,
		At:       at,
		EngineID: parts[2],
		Kind:     parts[3],
		Message:  parts[4],
	}, true
}
