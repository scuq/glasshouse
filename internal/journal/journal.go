// Package journal writes records with fields to the systemd journal through
// its native protocol, and to stderr as JSON where no journal runs.
package journal

import (
	"bytes"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"sort"
	"strings"
	"sync"
)

// Socket is the native socket of journald.
const Socket = "/run/systemd/journal/socket"

// Priorities of syslog(3).
const (
	PriErr     = 3
	PriWarning = 4
	PriNotice  = 5
	PriInfo    = 6
)

// Writer sends records.
type Writer struct {
	mu       sync.Mutex
	conn     *net.UnixConn
	fallback io.Writer
}

// Open gives a writer to the journal, or to fallback if the socket is
// missing.
func Open(fallback io.Writer) *Writer {
	w := &Writer{fallback: fallback}
	addr := &net.UnixAddr{Name: Socket, Net: "unixgram"}
	if c, err := net.DialUnix("unixgram", nil, addr); err == nil {
		w.conn = c
	}
	return w
}

// Send writes one record. The keys of fields must be uppercase field names of
// the journal, such as GLASSHOUSE_SUBJECT.
func (w *Writer) Send(priority int, message string, fields map[string]string) error {
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.conn == nil {
		return w.json(priority, message, fields)
	}
	msg := Encode(priority, message, fields)
	_, err := w.conn.Write(msg)
	return err
}

func (w *Writer) json(priority int, message string, fields map[string]string) error {
	rec := map[string]string{"PRIORITY": fmt.Sprint(priority), "MESSAGE": message}
	for k, v := range fields {
		rec[k] = v
	}
	b, err := json.Marshal(rec)
	if err != nil {
		return err
	}
	_, err = w.fallback.Write(append(b, '\n'))
	return err
}

// Encode gives the datagram of one record. A value with a newline uses the
// binary form of the protocol.
func Encode(priority int, message string, fields map[string]string) []byte {
	var b bytes.Buffer
	put := func(k, v string) {
		if strings.ContainsRune(v, '\n') {
			b.WriteString(k)
			b.WriteByte('\n')
			_ = binary.Write(&b, binary.LittleEndian, uint64(len(v)))
			b.WriteString(v)
			b.WriteByte('\n')
			return
		}
		b.WriteString(k)
		b.WriteByte('=')
		b.WriteString(v)
		b.WriteByte('\n')
	}
	put("PRIORITY", fmt.Sprint(priority))
	put("MESSAGE", message)
	put("SYSLOG_IDENTIFIER", "glasshouse-hub")
	keys := make([]string, 0, len(fields))
	for k := range fields {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		put(k, fields[k])
	}
	return b.Bytes()
}

// Close closes the socket.
func (w *Writer) Close() error {
	if w.conn != nil {
		return w.conn.Close()
	}
	return nil
}
