//go:build unix

package main

import (
	"errors"
	"os"
	"os/exec"
	"os/signal"
	"syscall"
	"testing"
	"time"
)

const licenseLine = `{"version":1,"message":"license_response","data":{"license_b64":"bGljZW5zZQ=="}}`

// waitForCalls returns once the fake provider has recorded want, which means
// the helper is inside that provider call.
func waitForCalls(t *testing.T, c *child, want string) {
	t.Helper()
	for deadline := time.Now().Add(5 * time.Second); ; time.Sleep(5 * time.Millisecond) {
		if b, err := os.ReadFile(c.calls); err == nil && string(b) == want {
			return
		}
		if time.Now().After(deadline) {
			t.Fatalf("provider call %q did not start", want)
		}
	}
}

// startBlockedCall leaves the helper inside a provider call that only
// cancellation or the provider timeout can end.
func startBlockedCall(t *testing.T, scenario string) (*child, string) {
	t.Helper()
	c := newChild(t, scenario, true)
	check(c, t)
	calls := "/get-request\n"
	line := startLine()
	if scenario == "block_decrypt" {
		if r := c.exchange(t, line); r["message"] != "license_request" {
			t.Fatal(r)
		}
		calls += "/decrypt-response\n"
		line = licenseLine
	}
	if err := c.writeRequest(line, 5*time.Second); err != nil {
		t.Fatal(err)
	}
	waitForCalls(t, c, calls)
	return c, calls
}

func sendSignal(t *testing.T, c *child, sig os.Signal) {
	t.Helper()
	if err := c.cmd.Process.Signal(sig); err != nil {
		t.Fatal(err)
	}
}

func expectInterrupted(t *testing.T, c *child, calls string) {
	t.Helper()
	r, err := c.reply(5 * time.Second)
	if err != nil {
		t.Fatal(err)
	}
	if r["error_code"] != "provider_unavailable" {
		t.Fatal(r)
	}
	c.finish(t, false)
	c.assertCalls(t, calls)
}

func TestSignalCancelsProviderCall(t *testing.T) {
	for _, tc := range []struct {
		name, scenario string
		signal         os.Signal
	}{
		{"SIGTERM during get-request", "block", syscall.SIGTERM},
		{"SIGINT during get-request", "block", os.Interrupt},
		{"SIGTERM during decrypt-response", "block_decrypt", syscall.SIGTERM},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if tc.signal == os.Interrupt && signal.Ignored(os.Interrupt) {
				t.Skip("SIGINT is ignored in this environment")
			}
			c, calls := startBlockedCall(t, tc.scenario)
			sendSignal(t, c, tc.signal)
			expectInterrupted(t, c, calls)
		})
	}
}

func TestIgnoredInterruptStaysIgnored(t *testing.T) {
	t.Setenv("HELPER_TEST_IGNORE_INTERRUPT", "1")
	c, calls := startBlockedCall(t, "block")
	sendSignal(t, c, os.Interrupt)
	replied := make(chan error, 1)
	go func() { _, err := c.out.Peek(1); replied <- err }()
	select {
	case err := <-replied:
		t.Fatalf("an ignored SIGINT ended the call: %v", err)
	case <-time.After(300 * time.Millisecond):
	}
	sendSignal(t, c, syscall.SIGTERM)
	select {
	case err := <-replied:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("SIGTERM did not end the call")
	}
	expectInterrupted(t, c, calls)
}

// Outside a provider call the helper is blocked reading stdin, so a signal must
// keep its default effect and end the process.
func TestSignalOutsideProviderCallEndsHelper(t *testing.T) {
	for _, tc := range []struct {
		name, scenario string
		afterLicense   bool
	}{
		{"waiting for start", "cached", false},
		{"waiting for license after a provider call", "fresh", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c := newChild(t, tc.scenario, true)
			check(c, t)
			if tc.afterLicense {
				if r := c.exchange(t, startLine()); r["message"] != "license_request" {
					t.Fatal(r)
				}
			}
			sendSignal(t, c, syscall.SIGTERM)
			exited := make(chan error, 1)
			go func() { exited <- c.wait() }()
			select {
			case err := <-exited:
				var exit *exec.ExitError
				if !errors.As(err, &exit) {
					t.Fatalf("exit: %v", err)
				}
				status, ok := exit.Sys().(syscall.WaitStatus)
				if !ok || !status.Signaled() || status.Signal() != syscall.SIGTERM {
					t.Fatalf("helper was not ended by the signal: %v", err)
				}
			case <-time.After(5 * time.Second):
				t.Fatal("helper ignored SIGTERM")
			}
		})
	}
}
