package game

import (
	"strings"
	"testing"
	"time"

	"golang.org/x/sys/unix"
)

func TestDisplayDropsStalledFrame(t *testing.T) {
	fds := make([]int, 2)
	if err := unix.Pipe(fds); err != nil {
		t.Fatal(err)
	}
	defer unix.Close(fds[0])
	defer unix.Close(fds[1])
	if err := unix.SetNonblock(fds[1], true); err != nil {
		t.Fatal(err)
	}
	screen := display{fd: fds[1]}
	done := make(chan error, 1)
	go func() { done <- screen.write(strings.Repeat("x", 1<<20)) }()
	select {
	case err := <-done:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(time.Second):
		t.Fatal("stalled output blocked input loop")
	}
}
