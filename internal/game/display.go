package game

import (
	"errors"
	"os"
	"time"

	"golang.org/x/sys/unix"
)

// A stalled terminal must not block steering, network updates or exit.
type display struct {
	fd int
}

func openDisplay() (*display, error) {
	fd := int(os.Stdout.Fd())
	if err := unix.SetNonblock(fd, true); err != nil {
		return nil, err
	}
	return &display{fd: fd}, nil
}

func (d *display) write(frameText string) error {
	data := []byte(frameText)
	deadline := time.Now().Add(30 * time.Millisecond)
	for len(data) > 0 {
		n, err := unix.Write(d.fd, data)
		if n > 0 {
			data = data[n:]
		}
		if err == nil && n > 0 {
			continue
		}
		if errors.Is(err, unix.EINTR) {
			continue
		}
		if err != nil && !errors.Is(err, unix.EAGAIN) {
			return err
		}
		if time.Now().After(deadline) {
			return nil
		}
		_, pollErr := unix.Poll([]unix.PollFd{{Fd: int32(d.fd), Events: unix.POLLOUT}}, 5)
		if pollErr != nil && !errors.Is(pollErr, unix.EINTR) {
			return pollErr
		}

	}
	return nil
}

func (d *display) close() {
	d.write("\033[0m\033[?25h\033[?1049l")
	unix.SetNonblock(d.fd, false)
}
