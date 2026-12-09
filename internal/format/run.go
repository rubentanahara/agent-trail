package format

import (
	"context"
	"errors"
	"fmt"
	"os/exec"
	"strings"
	"time"
)

const (
	runTimeout = 3 * time.Second
	waitDelay  = time.Second
	maxOutput  = 1 << 20
)

var errEmptyOutput = errors.New("no output")

func NewExec(timeout time.Duration) Runner {
	return func(ctx context.Context, dir, name string, args []string, stdin string) (Output, error) {
		ctx, cancel := context.WithTimeout(ctx, timeout)
		defer cancel()
		command := exec.CommandContext(ctx, name, args...)
		command.Dir = dir
		command.Stdin = strings.NewReader(stdin)
		command.WaitDelay = waitDelay
		var stdout, stderr cappedBuffer
		command.Stdout, command.Stderr = &stdout, &stderr
		err := command.Run()
		out := Output{Stdout: stdout.String(), Stderr: stderr.String()}
		switch {
		case errors.Is(ctx.Err(), context.DeadlineExceeded):
			return out, fmt.Errorf("%s timed out after %s", name, timeout)
		case stdout.truncated || stderr.truncated:
			return out, fmt.Errorf("%s printed more than %d bytes", name, maxOutput)
		}
		return out, err
	}
}

type cappedBuffer struct {
	data      []byte
	truncated bool
}

func (b *cappedBuffer) Write(p []byte) (int, error) {
	written := len(p)
	room := maxOutput - len(b.data)
	if written > room {
		b.truncated = true
		p = p[:room]
	}
	b.data = append(b.data, p...)
	return written, nil
}

func (b *cappedBuffer) String() string { return string(b.data) }

func failure(out Output, err error) error {
	message := strings.TrimSpace(out.Stderr)
	if message == "" {
		return err
	}
	return errors.New(message[:min(len(message), maxMessage)])
}
