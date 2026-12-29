//go:build (linux && !android) || darwin

package app

import (
	"errors"
	"io"

	"golang.org/x/sys/unix"
)

// A pipe wakes poll on shutdown without closing a descriptor under a reader.
func readNetwork(e *networkEvents, sockets ...int) (func() error, error) {
	closeAll := func() error {
		var err error
		for _, fd := range sockets {
			err = errors.Join(err, unix.Close(fd))
		}
		return err
	}
	var stop [2]int
	if err := unix.Pipe(stop[:]); err != nil {
		return nil, errors.Join(err, closeAll())
	}
	unix.CloseOnExec(stop[0])
	unix.CloseOnExec(stop[1])
	done := make(chan struct{})
	go func() {
		defer close(done)
		poll := []unix.PollFd{{Fd: int32(stop[0]), Events: unix.POLLIN}}
		for _, fd := range sockets {
			poll = append(poll, unix.PollFd{Fd: int32(fd), Events: unix.POLLIN})
		}
		buf := make([]byte, 1<<16)
		for {
			_, err := unix.Poll(poll, -1)
			if errors.Is(err, unix.EINTR) {
				continue
			}
			if err != nil {
				e.fail(err)
				return
			}
			if poll[0].Revents != 0 {
				return
			}
			for i, fd := range sockets {
				flags := poll[i+1].Revents
				if flags == 0 {
					continue
				}
				if flags&(unix.POLLHUP|unix.POLLNVAL) != 0 {
					e.fail(io.ErrUnexpectedEOF)
					return
				}
				n, err := unix.Read(fd, buf)
				switch {
				case errors.Is(err, unix.ENOBUFS):
					e.signal(true)
					continue
				case errors.Is(err, unix.EINTR), errors.Is(err, unix.EAGAIN):
					continue
				case err != nil:
					e.fail(err)
					return
				case n == 0:
					e.fail(io.ErrUnexpectedEOF)
					return
				case n == len(buf):
					e.signal(true)
					continue
				}
				change, lost := networkMessage(buf[:n])
				if change || lost {
					e.signal(lost)
				}
			}
		}
	}()
	return func() error {
		err := unix.Close(stop[1])
		<-done
		return errors.Join(err, unix.Close(stop[0]), closeAll())
	}, nil
}
