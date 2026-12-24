//go:build unix

package claudecli

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"
)

func TestRealRunnerTimeoutKillsGrandchildren(t *testing.T) {
	// WaitDelay alone unblocks Run but would leave the grandchild running
	// detached for the rest of the session; the process-group kill must take
	// it down together with claude.
	dir := t.TempDir()
	pidFile := filepath.Join(dir, "pid")
	ready := filepath.Join(dir, "ready")
	stub := writeScript(t, "#!/bin/sh\nsleep 30 &\necho $! > "+pidFile+"\ntouch "+ready+"\nwait\n")
	r := &realRunner{binary: stub, waitDelay: 100 * time.Millisecond}

	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	go func() {
		for ctx.Err() == nil {
			if _, err := os.Stat(ready); err == nil {
				cancel()
				return
			}
			time.Sleep(5 * time.Millisecond)
		}
	}()

	if _, err := r.Run(ctx, "", "anything"); err == nil {
		t.Fatal("expected error from a killed run, got nil")
	}

	raw, err := os.ReadFile(pidFile)
	if err != nil {
		t.Fatalf("read grandchild pid: %v", err)
	}
	pid, err := strconv.Atoi(strings.TrimSpace(string(raw)))
	if err != nil {
		t.Fatalf("parse grandchild pid %q: %v", raw, err)
	}
	// Signal 0 probes existence; poll briefly because init may not have
	// reaped the killed grandchild the instant Run returns.
	deadline := time.Now().Add(2 * time.Second)
	for syscall.Kill(pid, 0) == nil {
		if time.Now().After(deadline) {
			t.Fatalf("grandchild %d still alive after the timeout kill", pid)
		}
		time.Sleep(10 * time.Millisecond)
	}
}

func TestSetProcessGroupCancelMapsESRCHToProcessDone(t *testing.T) {
	// Regression test for the race where the process group exits on its own
	// between the deadline firing and Cancel's kill signal: syscall.Kill then
	// returns ESRCH, which must map to os.ErrProcessDone rather than a raw
	// error, or os/exec reports a successful run as failed.
	stub := writeScript(t, "#!/bin/sh\nexit 0\n")
	cmd := exec.CommandContext(t.Context(), stub)
	setProcessGroup(cmd)

	if err := cmd.Start(); err != nil {
		t.Fatalf("start: %v", err)
	}
	if err := cmd.Wait(); err != nil {
		t.Fatalf("wait: %v", err)
	}

	if err := cmd.Cancel(); !errors.Is(err, os.ErrProcessDone) {
		t.Fatalf("Cancel() after natural exit = %v, want os.ErrProcessDone", err)
	}
}

// childPID returns the pid a stub wrote and kills that process at the end.
func childPID(t *testing.T, file string) int {
	t.Helper()
	raw, err := os.ReadFile(file)
	if err != nil {
		t.Fatalf("read child pid: %v", err)
	}
	pid, err := strconv.Atoi(strings.TrimSpace(string(raw)))
	if err != nil {
		t.Fatalf("parse child pid %q: %v", raw, err)
	}
	t.Cleanup(func() { _ = syscall.Kill(pid, syscall.SIGKILL) })
	return pid
}

func TestRunForEffectWithChildHoldingOutput(t *testing.T) {
	pidFile := filepath.Join(t.TempDir(), "pid")
	stub := func(end string) Runner {
		return &realRunner{
			binary:    writeScript(t, "#!/bin/sh\nsleep 30 &\necho $! > "+pidFile+"\n"+end+"\n"),
			waitDelay: 100 * time.Millisecond,
		}
	}

	if err := RunForEffect(t.Context(), stub("exit 0"), "", "x"); err != nil {
		t.Errorf("completed command = %v, want success", err)
	}
	if err := syscall.Kill(childPID(t, pidFile), 0); err != nil {
		t.Errorf("the child was stopped: %v", err)
	}

	err := RunForEffect(t.Context(), stub("echo offline >&2; exit 1"), "", "x")
	childPID(t, pidFile)
	if err == nil || !strings.Contains(err.Error(), "offline") {
		t.Errorf("failed command = %v, want its message", err)
	}
}

// The limit passes after claude ended but while its child has the output.
func TestRunForEffectWhenLimitPassesAfterExit(t *testing.T) {
	for _, closes := range []bool{false, true} {
		t.Run("child closes output: "+strconv.FormatBool(closes), func(t *testing.T) {
			dir := t.TempDir()
			pidFile, release := filepath.Join(dir, "pid"), filepath.Join(dir, "release")
			letGo := func() { _ = os.WriteFile(release, nil, 0o600) }
			t.Cleanup(letGo)
			r := &realRunner{
				// The directory check ends the child when the test's cleanup
				// removes release before the child has seen it.
				binary: writeScript(t, "#!/bin/sh\n(while [ -d '"+dir+"' ] && [ ! -e '"+release+"' ]; do sleep 0.02; done) &\n"+
					"echo $$ > '"+pidFile+".new'\nmv '"+pidFile+".new' '"+pidFile+"'\nexit 0\n"),
				waitDelay: time.Second,
			}
			ctx, cancel := context.WithCancel(t.Context())
			defer cancel()
			go func() {
				for ctx.Err() == nil {
					time.Sleep(5 * time.Millisecond)
					raw, err := os.ReadFile(pidFile)
					if err != nil {
						continue
					}
					pid, err := strconv.Atoi(strings.TrimSpace(string(raw)))
					if err != nil || syscall.Kill(pid, 0) == nil {
						continue
					}
					// The process is reaped; let os/exec see that before the limit.
					time.Sleep(50 * time.Millisecond)
					cancel()
					if closes {
						letGo()
					}
				}
			}()

			err := RunForEffect(ctx, r, "", "x")
			if ctx.Err() == nil {
				t.Fatal("the command ended before the limit passed")
			}
			if closes && err != nil {
				t.Errorf("complete output = %v, want success", err)
			}
			if !closes && !errors.Is(err, exec.ErrWaitDelay) {
				t.Errorf("held output = %v, want exec.ErrWaitDelay", err)
			}
		})
	}
}
