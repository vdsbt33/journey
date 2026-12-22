package audio

import (
	"math"
	"sync"
	"time"
)

const (
	maxVoices          = 16
	defaultIdleTimeout = 4 * time.Second
)

// Sink receives mono 16-bit signed little-endian PCM chunks at SampleRate Hz.
type Sink interface {
	Write(pcm []int16) error
	Close() error
}

// OpenSinkFunc creates a new audio output sink on demand.
type OpenSinkFunc func() (Sink, error)

type voice struct {
	samples []float32
	pos     int
}

// Player mixes overlapping synthesized typewriter keystrokes and streams them
// lazily to a platform audio sink, auto-suspending after idle silence.
type Player struct {
	available   bool
	openSink    OpenSinkFunc
	idleTimeout time.Duration

	mu     sync.Mutex
	voices []voice
	closed bool

	wakeCh    chan struct{}
	stopCh    chan struct{}
	doneCh    chan struct{}
	started   bool
	closeOnce sync.Once
}

// NewPlayer creates a native audio Player if the current platform supports one.
func NewPlayer() *Player {
	return newPlayerWithSink(probeNativeAudio(), openDefaultSink, defaultIdleTimeout)
}

func newPlayerWithSink(available bool, openSink OpenSinkFunc, idleTimeout time.Duration) *Player {
	p := &Player{
		available:   available && openSink != nil,
		openSink:    openSink,
		idleTimeout: idleTimeout,
		wakeCh:      make(chan struct{}, 1),
		stopCh:      make(chan struct{}),
		doneCh:      make(chan struct{}),
	}
	if p.available {
		p.started = true
		go p.run()
	}
	return p
}

// Available reports whether native audio playback is supported on this system.
func (p *Player) Available() bool {
	return p != nil && p.available
}

// Play synthesizes and enqueues a typewriter sound event without blocking.
func (p *Player) Play(kind, profile string, volume float64) {
	if p == nil || !p.available {
		return
	}
	samples := Synthesize(kind, profile, volume, nil)
	if len(samples) == 0 {
		return
	}

	p.mu.Lock()
	if p.closed {
		p.mu.Unlock()
		return
	}
	p.voices = append(p.voices, voice{samples: samples})
	if len(p.voices) > maxVoices {
		p.voices = p.voices[len(p.voices)-maxVoices:]
	}
	p.mu.Unlock()

	select {
	case p.wakeCh <- struct{}{}:
	default:
	}
}

// Close stops the mixer goroutine and closes any active audio sink.
func (p *Player) Close() error {
	if p == nil {
		return nil
	}
	p.closeOnce.Do(func() {
		p.mu.Lock()
		p.closed = true
		p.voices = nil
		p.mu.Unlock()
		close(p.stopCh)
		if p.started {
			<-p.doneCh
		}
	})
	return nil
}

func (p *Player) hasVoices() bool {
	p.mu.Lock()
	defer p.mu.Unlock()
	return len(p.voices) > 0
}

func (p *Player) clearVoices() {
	p.mu.Lock()
	p.voices = nil
	p.mu.Unlock()
}

func (p *Player) mixChunk(mixBuf []float32, pcmBuf []int16) (active bool) {
	for i := range mixBuf {
		mixBuf[i] = 0
	}

	p.mu.Lock()
	if len(p.voices) > 0 {
		active = true
		kept := p.voices[:0]
		for i := range p.voices {
			v := p.voices[i]
			rem := len(v.samples) - v.pos
			n := len(mixBuf)
			if rem < n {
				n = rem
			}
			for j := 0; j < n; j++ {
				mixBuf[j] += v.samples[v.pos+j]
			}
			v.pos += n
			if v.pos < len(v.samples) {
				kept = append(kept, v)
			}
		}
		p.voices = kept
	}
	p.mu.Unlock()

	for i, v := range mixBuf {
		limited := math.Tanh(float64(v))
		scaled := int(math.Round(limited * 32767.0))
		if scaled > 32767 {
			scaled = 32767
		} else if scaled < -32768 {
			scaled = -32768
		}
		pcmBuf[i] = int16(scaled)
	}
	return active
}

func (p *Player) run() {
	defer close(p.doneCh)

	idleFrames := int(float64(SampleRate) * p.idleTimeout.Seconds())
	if idleFrames < chunkFrames {
		idleFrames = chunkFrames
	}

	mixBuf := make([]float32, chunkFrames)
	pcmBuf := make([]int16, chunkFrames)

	for {
		select {
		case <-p.stopCh:
			return
		case <-p.wakeCh:
		}

		if !p.hasVoices() {
			continue
		}

		sink, err := p.openSink()
		if err != nil {
			p.clearVoices()
			continue
		}

		silentFrames := 0
		for {
			select {
			case <-p.stopCh:
				_ = sink.Close()
				return
			default:
			}

			active := p.mixChunk(mixBuf, pcmBuf)
			if active {
				silentFrames = 0
			} else {
				silentFrames += chunkFrames
			}

			if err := sink.Write(pcmBuf); err != nil {
				_ = sink.Close()
				break
			}

			if silentFrames >= idleFrames && !p.hasVoices() {
				_ = sink.Close()
				break
			}
		}
	}
}
