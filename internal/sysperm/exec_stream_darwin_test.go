//go:build darwin && cgo

package sysperm

import (
	"bytes"
	"encoding/json"
	"net"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestExecStreamFrameRoundTrip(t *testing.T) {
	var buf bytes.Buffer
	payloads := [][]byte{[]byte("hello"), {}, bytes.Repeat([]byte("x"), 4096)}
	kinds := []byte{execStreamStdout, execStreamStderr, execStreamStdin}
	for index, payload := range payloads {
		if err := writeExecStreamFrame(&buf, kinds[index], payload); err != nil {
			t.Fatal(err)
		}
	}
	for index, want := range payloads {
		kind, got, err := readExecStreamFrame(&buf)
		if err != nil {
			t.Fatal(err)
		}
		if kind != kinds[index] || !bytes.Equal(got, want) {
			t.Fatalf("frame %d = kind %d payload %q, want kind %d payload %q", index, kind, got, kinds[index], want)
		}
	}
}

func TestHelperExecStreamForwardsStdioAndExitCode(t *testing.T) {
	socketDir, err := os.MkdirTemp("/tmp", "osd-test-*")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(socketDir)
	sockPath := filepath.Join(socketDir, "stream.sock")
	listener, err := net.Listen("unix", sockPath)
	if err != nil {
		t.Fatal(err)
	}
	defer listener.Close()
	type observed struct {
		stdout string
		stderr string
		exit   execStreamExitStatus
		err    error
	}
	resultCh := make(chan observed, 1)
	go func() {
		conn, acceptErr := listener.Accept()
		if acceptErr != nil {
			resultCh <- observed{err: acceptErr}
			return
		}
		defer conn.Close()
		if err := writeExecStreamFrame(conn, execStreamStdin, []byte("hello stdin\n")); err != nil {
			resultCh <- observed{err: err}
			return
		}
		if err := writeExecStreamFrame(conn, execStreamStdinEOF, nil); err != nil {
			resultCh <- observed{err: err}
			return
		}
		var stdout, stderr bytes.Buffer
		gotExit := false
		var exit execStreamExitStatus
		for !gotExit {
			kind, payload, readErr := readExecStreamFrame(conn)
			if readErr != nil {
				resultCh <- observed{stdout: stdout.String(), stderr: stderr.String(), exit: exit, err: readErr}
				return
			}
			switch kind {
			case execStreamStdout:
				stdout.Write(payload)
			case execStreamStderr:
				stderr.Write(payload)
			case execStreamExit:
				if err := json.Unmarshal(payload, &exit); err != nil {
					resultCh <- observed{err: err}
					return
				}
				gotExit = true
			}
		}
		resultCh <- observed{stdout: stdout.String(), stderr: stderr.String(), exit: exit}
	}()
	go func() {
		_ = helperExecStream(helperExecRequest{
			Command:      "/bin/sh",
			Args:         []string{"-c", "cat; printf 'err-output' >&2; exit 3"},
			StreamSocket: sockPath,
			TimeoutMs:    5000,
		})
	}()
	select {
	case got := <-resultCh:
		if got.err != nil {
			t.Fatal(got.err)
		}
		if got.stdout != "hello stdin\n" {
			t.Fatalf("stdout = %q", got.stdout)
		}
		if got.stderr != "err-output" {
			t.Fatalf("stderr = %q", got.stderr)
		}
		if got.exit.ExitCode != 3 || got.exit.Error != "" {
			t.Fatalf("exit = %+v, want code 3", got.exit)
		}
	case <-time.After(8 * time.Second):
		t.Fatal("timed out waiting for stream result")
	}
}
