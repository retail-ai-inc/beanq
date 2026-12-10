package resp2

import (
	"bufio"
	"bytes"
	"fmt"
	"io"
	"strings"
	"testing"
)

func frame(args ...string) string {
	var b strings.Builder
	fmt.Fprintf(&b, "*%d\r\n", len(args))
	for _, arg := range args {
		fmt.Fprintf(&b, "$%d\r\n%s\r\n", len(arg), arg)
	}
	return b.String()
}

type byteReader struct{ io.Reader }

func (r byteReader) Read(b []byte) (int, error) { return r.Reader.Read(b[:1]) }

func TestProtocolFragmentsBinaryAndPipeline(t *testing.T) {
	payload := "a\x00\r\n你好"
	wire := frame("BQ.PUBLISH", "c", "t", payload) + frame("PING")
	r := bufio.NewReader(byteReader{strings.NewReader(wire)})
	args, err := readCommand(r, 1024)
	if err != nil || len(args) != 4 || string(args[3]) != payload {
		t.Fatalf("args=%q err=%v", args, err)
	}
	args, err = readCommand(r, 1024)
	if err != nil || string(args[0]) != "PING" {
		t.Fatalf("args=%q err=%v", args, err)
	}
}

func TestProtocolRejectsInvalidFrames(t *testing.T) {
	for _, wire := range []string{
		"PING\r\n", "*0\r\n", "*17\r\n", "*-1\r\n", "*1\r\n$-1\r\n",
		"*1\r\n$999999999999999999999\r\n", "*1\r\n$1000\r\n",
		"*1\r\n$1\r\nx!!", "*1\r\n$+1\r\nx\r\n", "*1\n", "*1\r\n$3\r\nx",
	} {
		if _, err := readCommand(bufio.NewReader(strings.NewReader(wire)), 64); err == nil {
			t.Errorf("accepted %q", wire)
		}
	}
	wire := frame("PING", strings.Repeat("x", 40))
	if _, err := readCommand(bufio.NewReader(strings.NewReader(wire)), len(wire)-1); err == nil {
		t.Fatal("accepted aggregate overflow")
	}
}

func FuzzReadCommand(f *testing.F) {
	f.Add([]byte(frame("PING")))
	f.Add([]byte("*1\r\n$999999999\r\n"))
	f.Fuzz(func(t *testing.T, b []byte) { _, _ = readCommand(bufio.NewReader(bytes.NewReader(b)), 4096) })
}
