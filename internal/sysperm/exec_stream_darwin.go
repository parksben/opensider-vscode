//go:build darwin && cgo

package sysperm

import (
	"bytes"
	"context"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

const (
	execStreamStdin    byte = 1
	execStreamStdinEOF byte = 2
	execStreamStdout   byte = 3
	execStreamStderr   byte = 4
	execStreamExit     byte = 5
	execStreamMaxFrame      = 16 << 20
)

type execStreamExitStatus struct {
	ExitCode int    `json:"exitCode"`
	Error    string `json:"error,omitempty"`
}

func writeExecStreamFrame(w io.Writer, kind byte, payload []byte) error {
	if len(payload) > execStreamMaxFrame {
		return errors.New("exec stream frame too large")
	}
	var header [5]byte
	header[0] = kind
	binary.BigEndian.PutUint32(header[1:], uint32(len(payload)))
	if _, err := w.Write(header[:]); err != nil {
		return err
	}
	if len(payload) > 0 {
		_, err := w.Write(payload)
		return err
	}
	return nil
}

func readExecStreamFrame(r io.Reader) (byte, []byte, error) {
	var header [5]byte
	if _, err := io.ReadFull(r, header[:]); err != nil {
		return 0, nil, err
	}
	length := binary.BigEndian.Uint32(header[1:])
	if length > execStreamMaxFrame {
		return 0, nil, fmt.Errorf("exec stream frame too large: %d", length)
	}
	payload := make([]byte, int(length))
	if length > 0 {
		if _, err := io.ReadFull(r, payload); err != nil {
			return 0, nil, err
		}
	}
	return header[0], payload, nil
}

type execStreamWriter struct {
	conn net.Conn
	mu   *sync.Mutex
	kind byte
}

func (w execStreamWriter) Write(payload []byte) (int, error) {
	w.mu.Lock()
	defer w.mu.Unlock()
	if err := writeExecStreamFrame(w.conn, w.kind, payload); err != nil {
		return 0, err
	}
	return len(payload), nil
}

func helperExecStream(request helperExecRequest) error {
	conn, err := net.Dial("unix", request.StreamSocket)
	if err != nil {
		return err
	}
	defer conn.Close()
	ctx := context.Background()
	var cancel context.CancelFunc
	if request.TimeoutMs > 0 {
		ctx, cancel = context.WithTimeout(ctx, time.Duration(request.TimeoutMs)*time.Millisecond)
	} else {
		ctx, cancel = context.WithCancel(ctx)
	}
	defer cancel()
	writeMu := &sync.Mutex{}
	result := helperExecResult{}
	if strings.TrimSpace(request.Command) == "" {
		result.Error = "empty command"
		result.ExitCode = 2
	} else {
		cmd := exec.CommandContext(ctx, request.Command, request.Args...)
		if request.Dir != "" {
			cmd.Dir = request.Dir
		}
		if len(request.Env) > 0 {
			cmd.Env = request.Env
		}
		stdinPipe, pipeErr := cmd.StdinPipe()
		if pipeErr != nil {
			result.Error = pipeErr.Error()
			result.ExitCode = 1
		} else {
			cmd.Stdout = execStreamWriter{conn: conn, mu: writeMu, kind: execStreamStdout}
			cmd.Stderr = execStreamWriter{conn: conn, mu: writeMu, kind: execStreamStderr}
			if startErr := cmd.Start(); startErr != nil {
				result.Error = startErr.Error()
				result.ExitCode = 1
				_ = stdinPipe.Close()
			} else {
				done := make(chan struct{})
				go func() {
					defer close(done)
					for {
						kind, payload, readErr := readExecStreamFrame(conn)
						if readErr != nil {
							cancel()
							_ = stdinPipe.Close()
							return
						}
						switch kind {
						case execStreamStdin:
							if len(payload) > 0 {
								if _, writeErr := stdinPipe.Write(payload); writeErr != nil {
									cancel()
									_ = stdinPipe.Close()
									return
								}
							}
						case execStreamStdinEOF:
							_ = stdinPipe.Close()
							return
						}
					}
				}()
				runErr := cmd.Wait()
				_ = stdinPipe.Close()
				_ = conn.SetReadDeadline(time.Now())
				<-done
				if runErr != nil {
					result.Error = runErr.Error()
					var exitErr *exec.ExitError
					if errors.As(runErr, &exitErr) {
						result.ExitCode = exitErr.ExitCode()
						result.Error = ""
					} else {
						result.ExitCode = 1
					}
				}
			}
		}
	}
	payload, err := json.Marshal(execStreamExitStatus{ExitCode: result.ExitCode, Error: result.Error})
	if err != nil {
		return err
	}
	writeMu.Lock()
	err = writeExecStreamFrame(conn, execStreamExit, payload)
	writeMu.Unlock()
	return err
}

func runHelperExecStreamRequest(app string, request helperExecRequest, timeoutMs int) (int, error) {
	work, err := os.MkdirTemp("", "opensider-perm-exec-*")
	if err != nil {
		return 1, err
	}
	defer os.RemoveAll(work)
	socketDir := work
	sockPath := filepath.Join(socketDir, "stream.sock")
	if len(sockPath) >= 100 {
		socketDir, err = os.MkdirTemp("/tmp", "opensider-p-*")
		if err != nil {
			return 1, err
		}
		defer os.RemoveAll(socketDir)
		sockPath = filepath.Join(socketDir, "stream.sock")
	}
	listener, err := net.Listen("unix", sockPath)
	if err != nil {
		return 1, err
	}
	defer listener.Close()
	_ = os.Chmod(sockPath, 0o600)
	request.StreamSocket = sockPath
	request.ResultPath = ""
	raw, err := json.Marshal(request)
	if err != nil {
		return 1, err
	}
	requestPath := filepath.Join(work, "request.json")
	if err := os.WriteFile(requestPath, raw, 0o600); err != nil {
		return 1, err
	}

	ctx := context.Background()
	var cancel context.CancelFunc
	if timeoutMs > 0 {
		ctx, cancel = context.WithTimeout(ctx, time.Duration(timeoutMs+10_000)*time.Millisecond)
		defer cancel()
	}
	openCmd := exec.CommandContext(ctx, "open", "-W", "-n", app, "--args", "--permission-helper", "--exec-request", requestPath)
	var openOutput bytes.Buffer
	openCmd.Stdout = &openOutput
	openCmd.Stderr = &openOutput
	if err := openCmd.Start(); err != nil {
		return 1, fmt.Errorf("helper run failed: %w", err)
	}
	openDone := make(chan error, 1)
	go func() { openDone <- openCmd.Wait() }()

	type acceptResult struct {
		conn net.Conn
		err  error
	}
	acceptCh := make(chan acceptResult, 1)
	go func() {
		conn, acceptErr := listener.Accept()
		acceptCh <- acceptResult{conn: conn, err: acceptErr}
	}()

	var conn net.Conn
	select {
	case accepted := <-acceptCh:
		if accepted.err != nil {
			return 1, fmt.Errorf("helper stream accept: %w", accepted.err)
		}
		conn = accepted.conn
	case openErr := <-openDone:
		if openErr == nil {
			return 1, errors.New("helper exited before opening stream")
		}
		return 1, fmt.Errorf("helper run failed: %w: %s", openErr, strings.TrimSpace(openOutput.String()))
	case <-time.After(30 * time.Second):
		return 1, errors.New("helper stream did not connect")
	}
	_ = listener.Close()
	defer conn.Close()

	stdinDone := make(chan struct{})
	go func() {
		defer close(stdinDone)
		stat, statErr := os.Stdin.Stat()
		if statErr != nil || stat.Mode()&os.ModeCharDevice != 0 {
			_ = writeExecStreamFrame(conn, execStreamStdinEOF, nil)
			return
		}
		buf := make([]byte, 32*1024)
		for {
			n, readErr := os.Stdin.Read(buf)
			if n > 0 {
				if writeErr := writeExecStreamFrame(conn, execStreamStdin, buf[:n]); writeErr != nil {
					return
				}
			}
			if readErr != nil {
				break
			}
		}
		_ = writeExecStreamFrame(conn, execStreamStdinEOF, nil)
	}()

	var exit execStreamExitStatus
	gotExit := false
	var streamErr error
	for {
		kind, payload, readErr := readExecStreamFrame(conn)
		if readErr != nil {
			if readErr != io.EOF && !gotExit {
				streamErr = fmt.Errorf("helper stream: %w", readErr)
			}
			break
		}
		switch kind {
		case execStreamStdout:
			_, _ = os.Stdout.Write(payload)
		case execStreamStderr:
			_, _ = os.Stderr.Write(payload)
		case execStreamExit:
			if unmarshalErr := json.Unmarshal(payload, &exit); unmarshalErr != nil {
				streamErr = errors.New("helper stream returned an invalid exit status")
			} else {
				gotExit = true
			}
		}
		if gotExit {
			break
		}
	}
	_ = conn.Close()
	select {
	case <-stdinDone:
	case <-time.After(100 * time.Millisecond):
	}
	select {
	case <-openDone:
	case <-time.After(5 * time.Second):
	}
	if !gotExit {
		if streamErr != nil {
			return 1, streamErr
		}
		return 1, errors.New("helper stream ended without exit status")
	}
	if exit.Error != "" {
		return exit.ExitCode, errors.New(exit.Error)
	}
	return exit.ExitCode, nil
}
