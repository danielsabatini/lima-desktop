package lima

import (
	"bytes"
	"io"
	"time"
)

const (
	// followInterval is how often the output of a running command is read.
	followInterval = 250 * time.Millisecond
	// maxLineBytes discards lines too long to be a message.
	maxLineBytes = 64 << 10
)

// follow reads the lines that a process appends to file and gives them to onLine
// until the returned function is called, which reads what remains and waits.
//
// It reads by position, so the offset shared with the process, where it writes,
// never moves.
func follow(file io.ReaderAt, onLine func([]byte)) (stop func()) {
	if onLine == nil {
		return func() {
			// Nothing was started.
		}
	}
	done := make(chan struct{})
	stopped := make(chan struct{})
	go func() {
		defer close(stopped)
		reader := lineReader{file: file, onLine: onLine}
		ticker := time.NewTicker(followInterval)
		defer ticker.Stop()
		for {
			select {
			case <-ticker.C:
				reader.read()
			case <-done:
				reader.read()
				return
			}
		}
	}()
	return func() {
		close(done)
		<-stopped
	}
}

// lineReader splits a growing file into lines.
type lineReader struct {
	file   io.ReaderAt
	onLine func([]byte)
	offset int64
	// partial is the start of a line not yet finished.
	partial []byte
}

// read consumes what the file gained since the last call. A failure only delays
// the progress, so it is tried again at the next call.
func (r *lineReader) read() {
	buffer := make([]byte, 32<<10)
	for {
		n, err := r.file.ReadAt(buffer, r.offset)
		r.offset += int64(n)
		r.split(buffer[:n])
		if n == 0 || err != nil {
			return
		}
	}
}

// split gives the finished lines to onLine. Progress bars end lines with "\r".
func (r *lineReader) split(data []byte) {
	for {
		end := bytes.IndexAny(data, "\r\n")
		if end < 0 {
			break
		}
		if line := append(r.partial, data[:end]...); len(line) > 0 && len(line) <= maxLineBytes {
			r.onLine(line)
		}
		r.partial, data = nil, data[end+1:]
	}
	// One byte above the limit marks the line as too long.
	r.partial = append(r.partial, data[:min(len(data), maxLineBytes+1-len(r.partial))]...)
}
