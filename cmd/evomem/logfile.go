package main

import (
	"fmt"
	"os"
	"sync"
)

// accessLogMaxBytes is where an access log written to a file moves aside.
// Two files of this size are what is kept: tens of thousands of request lines
// each, at the line length ADR-0035 shows.
const accessLogMaxBytes = 10 << 20

// logFile is an append-only file that keeps itself bounded (ADR-0048).
//
// Past max bytes the file is renamed to path.1, replacing the one before, and
// a fresh one is started. The rotation is done here, by the process that holds
// the file open, because a rotation from outside cannot be: launchd opens
// StandardErrorPath once, and newsyslog renaming it leaves this process
// writing to the renamed file until it restarts.
type logFile struct {
	mu   sync.Mutex
	path string
	max  int64
	f    *os.File
	size int64
}

func openLogFile(path string, max int64) (*logFile, error) {
	l := &logFile{path: path, max: max}
	if err := l.open(); err != nil {
		return nil, err
	}
	return l, nil
}

func (l *logFile) open() error {
	f, err := os.OpenFile(l.path, os.O_WRONLY|os.O_APPEND|os.O_CREATE, 0o600)
	if err != nil {
		return fmt.Errorf("access log: %w", err)
	}
	info, err := f.Stat()
	if err != nil {
		f.Close()
		return fmt.Errorf("access log: %w", err)
	}
	l.f, l.size = f, info.Size()
	return nil
}

// Write appends p, moving the file aside first when p would take it past its
// size. A line is never split across two files.
func (l *logFile) Write(p []byte) (int, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.size > 0 && l.size+int64(len(p)) > l.max {
		if err := l.rotate(); err != nil {
			return 0, err
		}
	}
	n, err := l.f.Write(p)
	l.size += int64(n)
	return n, err
}

func (l *logFile) rotate() error {
	if err := l.f.Close(); err != nil {
		return fmt.Errorf("access log: %w", err)
	}
	if err := os.Rename(l.path, l.path+".1"); err != nil {
		return fmt.Errorf("access log: %w", err)
	}
	return l.open()
}

func (l *logFile) Close() error {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.f.Close()
}
