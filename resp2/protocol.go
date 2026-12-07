// Package resp2 exposes Beanq publishing over a bounded RESP2 TCP transport.
package resp2

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"strconv"
)

var errProtocol = errors.New("invalid or oversized RESP2 command")

// readCommand accepts arrays of non-null bulk strings only. Bounds are checked
// before allocation, including the aggregate frame size and argument count.
func readCommand(r *bufio.Reader, limit int) ([][]byte, error) {
	remaining := limit
	line := func() ([]byte, error) {
		b, err := r.ReadSlice('\n')
		if err != nil {
			return nil, err
		}
		remaining -= len(b)
		if remaining < 0 || len(b) < 3 || len(b) > 32 || b[len(b)-2] != '\r' {
			return nil, errProtocol
		}
		return b[:len(b)-2], nil
	}
	header, err := line()
	if err != nil {
		return nil, err
	}
	n, err := length(header, '*')
	if err != nil || n < 1 || n > 16 {
		return nil, errProtocol
	}
	args := make([][]byte, n)
	for i := range args {
		header, err = line()
		if err != nil {
			return nil, err
		}
		size, err := length(header, '$')
		if err != nil || remaining < 2 || size > remaining-2 {
			return nil, errProtocol
		}
		b := make([]byte, size+2)
		if _, err := io.ReadFull(r, b); err != nil {
			return nil, err
		}
		if b[size] != '\r' || b[size+1] != '\n' {
			return nil, errProtocol
		}
		remaining -= len(b)
		args[i] = b[:size]
	}
	return args, nil
}

func length(b []byte, prefix byte) (int, error) {
	if len(b) < 2 || b[0] != prefix {
		return 0, errProtocol
	}
	for _, c := range b[1:] {
		if c < '0' || c > '9' {
			return 0, errProtocol
		}
	}
	n, err := strconv.Atoi(string(b[1:]))
	return n, err
}

type reply struct {
	kind byte
	text string
}

func (v reply) write(w *bufio.Writer) error {
	if v.kind == '_' {
		_, err := w.WriteString("$-1\r\n")
		return err
	}
	if v.kind == '*' {
		_, err := w.WriteString(v.text)
		return err
	}
	if v.kind == '$' {
		_, err := fmt.Fprintf(w, "$%d\r\n%s\r\n", len(v.text), v.text)
		return err
	}
	_, err := fmt.Fprintf(w, "%c%s\r\n", v.kind, v.text)
	return err
}

func failure(message string) reply { return reply{'-', message} }
