package main

import (
	"bufio"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
)

// The child process harness shared by the executable tests, and its synthetic
// request and reply helpers.

// Capture a bounded prefix while continuing to drain all child stderr.
const maxCapturedStderr = 16 << 10

type safeBuffer struct {
	mu   sync.Mutex
	b    strings.Builder
	seen bool
}

func (b *safeBuffer) Write(p []byte) (int, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	n := len(p)
	if n > 0 {
		b.seen = true
	}
	remaining := maxCapturedStderr - b.b.Len()
	if remaining > n {
		remaining = n
	}
	if remaining > 0 {
		_, _ = b.b.Write(p[:remaining])
	}
	return n, nil
}
func (b *safeBuffer) String() string  { b.mu.Lock(); defer b.mu.Unlock(); return b.b.String() }
func (b *safeBuffer) HasOutput() bool { b.mu.Lock(); defer b.mu.Unlock(); return b.seen }

type shutdownResult struct {
	output           []byte
	readErr, waitErr error
	timedOut         bool
}
type child struct {
	cmd      *exec.Cmd
	in       io.WriteCloser
	out      *bufio.Reader
	stdout   io.ReadCloser
	err      safeBuffer
	calls    string
	waitOnce sync.Once
	waitDone chan struct{}
	waitErr  error
}

func newChild(t *testing.T, scenario string, config bool) *child {
	t.Helper()
	dir := t.TempDir()
	cfg := filepath.Join(dir, "config.json")
	calls := filepath.Join(dir, "calls")
	if config {
		if err := os.WriteFile(cfg, []byte(`{"api_key":"synthetic-credential","scheme":"ChromeCDM","service":"synthetic","service_certificate_b64":"Y2VydA==","get_cached_keys":true}`), 0600); err != nil {
			t.Fatal(err)
		}
		setAccess(t, cfg, 0600)
	}
	cmd := exec.Command(os.Args[0], "-test.run=^TestHelperProcess$")
	cmd.Env = append(os.Environ(), "HELPER_TEST_PROCESS=1", "HELPER_TEST_SCENARIO="+scenario, "HELPER_TEST_CALLS="+calls, "WIDEVINE_HELPER_CONFIG="+cfg)
	c := newCommandChild(t, cmd)
	c.calls = calls
	return c
}
func newCommandChild(t *testing.T, cmd *exec.Cmd) *child {
	t.Helper()
	c := &child{cmd: cmd, waitDone: make(chan struct{})}
	var err error
	c.in, err = cmd.StdinPipe()
	if err != nil {
		t.Fatal(err)
	}
	c.stdout, err = cmd.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	c.out = bufio.NewReaderSize(c.stdout, 1<<20)
	cmd.WaitDelay = time.Second
	cmd.Stderr = &c.err
	if err = cmd.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = c.cmd.Process.Kill(); _ = c.in.Close(); _ = c.stdout.Close(); c.wait() })
	return c
}
func (c *child) wait() error {
	c.waitOnce.Do(func() { go func() { c.waitErr = c.cmd.Wait(); close(c.waitDone) }() })
	<-c.waitDone
	return c.waitErr
}
func (c *child) stop() { _ = c.cmd.Process.Kill(); _ = c.in.Close(); _ = c.stdout.Close() }
func (c *child) writeRequest(line string, timeout time.Duration) error {
	done := make(chan error, 1)
	go func() { _, err := io.WriteString(c.in, line+"\n"); done <- err }()
	timer := time.NewTimer(timeout)
	defer timer.Stop()
	select {
	case err := <-done:
		return err
	case <-timer.C:
		c.stop()
		<-done
		return errors.New("request write timed out")
	}
}
func (c *child) request(line string, timeout time.Duration) (map[string]any, error) {
	deadline := time.Now().Add(timeout)
	if err := c.writeRequest(line, time.Until(deadline)); err != nil {
		return nil, err
	}
	return c.reply(time.Until(deadline))
}

// reply reads one reply frame without sending a request.
func (c *child) reply(timeout time.Duration) (map[string]any, error) {
	type result struct {
		line string
		err  error
	}
	ch := make(chan result, 1)
	go func() { b, e := c.out.ReadSlice('\n'); ch <- result{string(b), e} }()
	timer := time.NewTimer(timeout)
	defer timer.Stop()
	select {
	case r := <-ch:
		if errors.Is(r.err, bufio.ErrBufferFull) {
			c.stop()
			return nil, errors.New("oversized reply")
		}
		if r.err != nil {
			return nil, fmt.Errorf("reply read: %w", r.err)
		}
		if len(r.line) > 1<<20 {
			return nil, errors.New("oversized reply")
		}
		var obj map[string]any
		if json.Unmarshal([]byte(r.line), &obj) != nil {
			return nil, errors.New("invalid reply")
		}
		return obj, nil
	case <-timer.C:
		c.stop()
		<-ch
		return nil, errors.New("reply read timed out")
	}
}
func (c *child) exchange(t *testing.T, line string) map[string]any {
	t.Helper()
	r, err := c.request(line, 5*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	return r
}
func (c *child) shutdown(timeout time.Duration) shutdownResult {
	_ = c.in.Close()
	done := make(chan shutdownResult, 1)
	go func() {
		b, readErr := io.ReadAll(io.LimitReader(c.out, (1<<20)+1))
		if len(b) > 1<<20 {
			_ = c.cmd.Process.Kill()
			_ = c.stdout.Close()
		}
		waitErr := c.wait()
		done <- shutdownResult{output: b, readErr: readErr, waitErr: waitErr}
	}()
	timer := time.NewTimer(timeout)
	defer timer.Stop()
	select {
	case result := <-done:
		return result
	case <-timer.C:
		c.stop()
		result := <-done
		result.timedOut = true
		return result
	}
}

func (c *child) finish(t *testing.T, success bool) {
	t.Helper()
	r := c.shutdown(5 * time.Second)
	if r.timedOut {
		t.Fatal("child shutdown timed out")
	}
	if (r.waitErr == nil) != success {
		t.Fatalf("exit error: %v", r.waitErr)
	}
	if c.err.HasOutput() {
		t.Fatal("unexpected stderr")
	}
	if r.readErr != nil || len(r.output) != 0 {
		t.Fatalf("extra stdout (%d bytes): %v", len(r.output), r.readErr)
	}
}
func (c *child) assertCalls(t *testing.T, want string) {
	t.Helper()
	b, e := os.ReadFile(c.calls)
	if os.IsNotExist(e) {
		b = nil
	} else if e != nil {
		t.Fatal(e)
	}
	if string(b) != want {
		t.Fatalf("provider calls %q want %q", b, want)
	}
}
func check(c *child, t *testing.T) {
	t.Helper()
	r := c.exchange(t, `{"version":1,"message":"check","data":{"api":"widevine"}}`)
	if r["message"] != "check_ok" {
		t.Fatalf("check: %v", r)
	}
	d := r["data"].(map[string]any)
	if fmt.Sprint(d["capabilities"]) != "[cache]" {
		t.Fatal(d)
	}
}

// psshBox returns a synthetic version 0 PSSH box holding data.
func psshBox(data []byte) []byte {
	box := make([]byte, 32+len(data))
	binary.BigEndian.PutUint32(box, uint32(len(box)))
	copy(box[4:], "pssh")
	copy(box[12:], []byte{0xed, 0xef, 0x8b, 0xa9, 0x79, 0xd6, 0x4a, 0xce, 0xa3, 0xc8, 0x27, 0xdc, 0xd5, 0x1d, 0x21, 0xed})
	binary.BigEndian.PutUint32(box[28:], uint32(len(data)))
	copy(box[32:], data)
	return box
}
func startLine() string {
	return fmt.Sprintf(`{"version":1,"message":"widevine_start","data":{"asin":"SYNTHETIC","pssh_b64":%q}}`, base64.StdEncoding.EncodeToString(psshBox(nil)))
}
func assertKeys(t *testing.T, reply map[string]any) {
	t.Helper()
	data, ok := reply["data"].(map[string]any)
	if !ok {
		t.Fatal("missing data")
	}
	keys, ok := data["keys"].([]any)
	if !ok || len(keys) != 1 {
		t.Fatal("wrong keys")
	}
	key, ok := keys[0].(map[string]any)
	if !ok || key["kid_b64"] != "AAAAAAAAAAAAAAAAAAAAAQ==" || key["key_b64"] != "AAAAAAAAAAAAAAAAAAAAAg==" {
		t.Fatal("wrong key material")
	}
}
