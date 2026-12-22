//go:build linux

package audio

import (
	"encoding/binary"
	"errors"
	"io"
	"os/exec"
	"time"
)

type pipeCandidate struct {
	name string
	args []string
}

var pipeCandidates = []pipeCandidate{
	{
		name: "pw-cat",
		args: []string{
			"--playback", "--raw",
			"--rate", "44100",
			"--channels", "1",
			"--format", "s16",
			"--latency", "25ms",
			"-",
		},
	},
	{
		name: "paplay",
		args: []string{
			"--raw",
			"--rate=44100",
			"--channels=1",
			"--format=s16le",
			"--latency-msec=25",
		},
	},
	{
		name: "aplay",
		args: []string{
			"-q", "-t", "raw",
			"-r", "44100",
			"-c", "1",
			"-f", "S16_LE",
		},
	},
}

func hasPipePlayer() bool {
	for _, c := range pipeCandidates {
		if _, err := exec.LookPath(c.name); err == nil {
			return true
		}
	}
	return false
}

type pipeSink struct {
	cmd   *exec.Cmd
	stdin io.WriteCloser
	buf   []byte
}

func openPipeSink() (Sink, error) {
	for _, c := range pipeCandidates {
		path, err := exec.LookPath(c.name)
		if err != nil {
			continue
		}
		cmd := exec.Command(path, c.args...)
		stdin, err := cmd.StdinPipe()
		if err != nil {
			continue
		}
		if err := cmd.Start(); err != nil {
			_ = stdin.Close()
			continue
		}
		return &pipeSink{
			cmd:   cmd,
			stdin: stdin,
		}, nil
	}
	return nil, errors.New("no linux audio pipe player found (pw-cat/paplay/aplay)")
}

func (s *pipeSink) Write(pcm []int16) error {
	need := len(pcm) * 2
	if cap(s.buf) < need {
		s.buf = make([]byte, need)
	}
	out := s.buf[:need]
	for i, sample := range pcm {
		binary.LittleEndian.PutUint16(out[i*2:], uint16(sample))
	}
	_, err := s.stdin.Write(out)
	return err
}

func (s *pipeSink) Close() error {
	err := s.stdin.Close()
	waitDone := make(chan struct{})
	go func() {
		_ = s.cmd.Wait()
		close(waitDone)
	}()
	select {
	case <-waitDone:
	case <-time.After(500 * time.Millisecond):
		if s.cmd.Process != nil {
			_ = s.cmd.Process.Kill()
		}
		<-waitDone
	}
	return err
}
