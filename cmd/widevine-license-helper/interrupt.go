package main

import (
	"context"
	"os"
	"os/signal"
	"syscall"
)

// providerCallContext derives the context for one provider exchange. SIGINT or
// SIGTERM cancels it, so the session can record why it ended. The signals are
// caught only until release is called: at all other times they keep their
// default behavior, which ends a helper that is blocked reading stdin.
//
// release reports whether the exchange was interrupted, by a signal or by the
// parent context. Call it exactly once.
func providerCallContext(parent context.Context) (ctx context.Context, release func() (interrupted bool)) {
	ctx, cancel := context.WithCancel(parent)
	// A SIGINT that was ignored at startup stays ignored.
	watched := []os.Signal{syscall.SIGTERM}
	if !signal.Ignored(os.Interrupt) {
		watched = append(watched, os.Interrupt)
	}
	signals := make(chan os.Signal, 1)
	signal.Notify(signals, watched...)
	signalled := false
	done := make(chan struct{})
	go func() {
		defer close(done)
		for range signals {
			signalled = true
			cancel()
		}
	}()
	return ctx, func() bool {
		// Stop guarantees no later send, so closing is safe and a signal that
		// has already arrived is still counted.
		signal.Stop(signals)
		close(signals)
		<-done
		defer cancel()
		return signalled || parent.Err() != nil
	}
}
