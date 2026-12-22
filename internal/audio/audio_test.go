package audio

import (
	"errors"
	"math"
	"math/rand/v2"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func rms(samples []float32) float64 {
	if len(samples) == 0 {
		return 0
	}
	var sum float64
	for _, s := range samples {
		v := float64(s)
		sum += v * v
	}
	return math.Sqrt(sum / float64(len(samples)))
}

func TestSynthesizeProfilesAndKinds(t *testing.T) {
	profiles := []string{"vintage", "mechanical", "soft"}
	kinds := []string{"key", "space", "backspace", "enter"}

	for _, profile := range profiles {
		for _, kind := range kinds {
			rng := rand.New(rand.NewPCG(42, 7))
			buf := Synthesize(kind, profile, 0.7, rng)
			if len(buf) == 0 {
				t.Fatalf("expected samples for profile=%s kind=%s", profile, kind)
			}
			r := rms(buf)
			if r <= 0.001 || math.IsNaN(r) || math.IsInf(r, 0) {
				t.Fatalf("unexpected RMS %v for profile=%s kind=%s", r, profile, kind)
			}
			for i, s := range buf {
				if math.IsNaN(float64(s)) || math.IsInf(float64(s), 0) {
					t.Fatalf("invalid sample %v at %d for profile=%s kind=%s", s, i, profile, kind)
				}
			}
		}
	}

	keyLen := len(Synthesize("key", "vintage", 0.5, rand.New(rand.NewPCG(1, 2))))
	enterLen := len(Synthesize("enter", "vintage", 0.5, rand.New(rand.NewPCG(1, 2))))
	if enterLen <= keyLen {
		t.Fatalf("expected enter(%d) > key(%d)", enterLen, keyLen)
	}
}

func TestSynthesizeIgnoredAndVolumeScaling(t *testing.T) {
	if got := Synthesize("ignore", "vintage", 0.8, nil); got != nil {
		t.Fatalf("expected nil for ignore kind, got %d samples", len(got))
	}
	if got := Synthesize("unknown", "vintage", 0.8, nil); got != nil {
		t.Fatalf("expected nil for unknown kind, got %d samples", len(got))
	}
	if got := Synthesize("key", "vintage", 0, nil); got != nil {
		t.Fatalf("expected nil for zero volume, got %d samples", len(got))
	}

	quiet := Synthesize("key", "vintage", 0.25, rand.New(rand.NewPCG(99, 100)))
	loud := Synthesize("key", "vintage", 0.95, rand.New(rand.NewPCG(99, 100)))
	if rms(loud) <= rms(quiet) {
		t.Fatalf("expected loud RMS (%v) > quiet RMS (%v)", rms(loud), rms(quiet))
	}
}

func maxAbs(samples []float32) float64 {
	var m float64
	for _, s := range samples {
		a := math.Abs(float64(s))
		if a > m {
			m = a
		}
	}
	return m
}

func TestSynthesizeEnterMechanical(t *testing.T) {
	profiles := []string{"vintage", "mechanical", "soft"}
	rmsByProfile := make(map[string]float64)

	for _, profile := range profiles {
		enter := Synthesize("enter", profile, 0.7, rand.New(rand.NewPCG(12, 34)))

		if maxAbs(enter) > 1.25 {
			t.Fatalf("enter clips for profile=%s: maxAbs=%v", profile, maxAbs(enter))
		}

		// Verify mechanical enter has energy in both ratchet/zip (0..120 ms) and stop-clunk (125..200 ms).
		earlyEnd := int(math.Round(0.120 * SampleRate))
		stopStart := int(math.Round(0.125 * SampleRate))
		stopEnd := int(math.Round(0.200 * SampleRate))
		if rms(enter[:earlyEnd]) <= 0.005 {
			t.Fatalf("expected audible early ratchet/zip energy for profile=%s, got %v", profile, rms(enter[:earlyEnd]))
		}
		if rms(enter[stopStart:stopEnd]) <= 0.005 {
			t.Fatalf("expected audible stop-clunk energy for profile=%s, got %v", profile, rms(enter[stopStart:stopEnd]))
		}

		rmsByProfile[profile] = rms(enter)
	}

	if math.Abs(rmsByProfile["vintage"]-rmsByProfile["soft"]) < 0.001 {
		t.Fatalf("expected vintage (%v) and soft (%v) enter RMS to differ noticeably", rmsByProfile["vintage"], rmsByProfile["soft"])
	}
}

func TestSynthesizePerKeyVintageVariation(t *testing.T) {
	a := Synthesize("key:2.0.5", "vintage", 0.7, rand.New(rand.NewPCG(77, 88)))
	b := Synthesize("key:1.4.27", "vintage", 0.7, rand.New(rand.NewPCG(77, 88)))
	if len(a) == 0 || len(a) != len(b) {
		t.Fatalf("expected matching non-empty lengths, got %d and %d", len(a), len(b))
	}

	var diffSq float64
	for i := range a {
		d := float64(a[i] - b[i])
		diffSq += d * d
	}
	diffRMS := math.Sqrt(diffSq / float64(len(a)))
	if diffRMS <= 0.005 {
		t.Fatalf("expected distinct vintage waveforms for different keys, diffRMS=%v", diffRMS)
	}

	malformed := Synthesize("key:bad", "vintage", 0.7, rand.New(rand.NewPCG(77, 88)))
	if len(malformed) == 0 || rms(malformed) <= 0.001 {
		t.Fatalf("expected malformed key token to fall back cleanly, len=%d rms=%v", len(malformed), rms(malformed))
	}
	plain := Synthesize("key", "vintage", 0.7, rand.New(rand.NewPCG(77, 88)))
	if len(plain) == 0 || rms(plain) <= 0.001 {
		t.Fatalf("expected plain key kind to synthesize cleanly, len=%d rms=%v", len(plain), rms(plain))
	}

	for _, kind := range []string{"key:2.0.5", "space", "backspace"} {
		buf := Synthesize(kind, "vintage", 0.9, rand.New(rand.NewPCG(55, 66)))
		if maxAbs(buf) > 1.25 {
			t.Fatalf("vintage %s clips: maxAbs=%v", kind, maxAbs(buf))
		}
	}
}

func goertzelPower(samples []float32, freq float64) float64 {
	n := len(samples)
	if n == 0 {
		return 0
	}
	w := 2 * math.Pi * freq / SampleRate
	coeff := 2 * math.Cos(w)
	var s1, s2 float64
	for _, x := range samples {
		s0 := float64(x) + coeff*s1 - s2
		s2 = s1
		s1 = s0
	}
	return s1*s1 + s2*s2 - coeff*s1*s2
}

func TestSynthesizeVintageCrispNonBassyUncompressed(t *testing.T) {
	key := Synthesize("key:2.0.5", "vintage", 0.55, rand.New(rand.NewPCG(101, 202)))
	peak := maxAbs(key)
	r := rms(key)
	if peak > 0.65 {
		t.Fatalf("expected uncompressed headroom at vol=0.55 (<=0.65), got peak=%v", peak)
	}
	crest := peak / r
	if crest < 4.0 {
		t.Fatalf("expected crisp crest factor (>=4.0), got %v (peak=%v rms=%v)", crest, peak, r)
	}

	var bassPower, crispPower float64
	bassFreqs := []float64{80, 120, 160, 200, 240}
	crispFreqs := []float64{1500, 2500, 3500, 5000, 7000}
	for _, f := range bassFreqs {
		bassPower += goertzelPower(key, f)
	}
	for _, f := range crispFreqs {
		crispPower += goertzelPower(key, f)
	}
	bassAvg := bassPower / float64(len(bassFreqs))
	crispAvg := crispPower / float64(len(crispFreqs))
	if bassAvg >= 0.15*crispAvg {
		t.Fatalf("vintage key too bassy: bassAvg=%v crispAvg=%v ratio=%v", bassAvg, crispAvg, bassAvg/crispAvg)
	}

	var coreSnapPower, harshPower float64
	coreSnapFreqs := []float64{1500, 2500, 3500}
	harshFreqs := []float64{9000, 11000, 13000}
	for _, f := range coreSnapFreqs {
		coreSnapPower += goertzelPower(key, f)
	}
	for _, f := range harshFreqs {
		harshPower += goertzelPower(key, f)
	}
	coreSnapAvg := coreSnapPower / float64(len(coreSnapFreqs))
	harshAvg := harshPower / float64(len(harshFreqs))
	if harshAvg >= 0.35*coreSnapAvg {
		t.Fatalf("vintage key too harsh/piercing: harshAvg=%v coreSnapAvg=%v ratio=%v", harshAvg, coreSnapAvg, harshAvg/coreSnapAvg)
	}

	for _, kind := range []string{"key:2.0.5", "space", "backspace", "enter"} {
		buf := Synthesize(kind, "vintage", 0.9, rand.New(rand.NewPCG(303, 404)))
		if maxAbs(buf) > 0.95 {
			t.Fatalf("vintage %s too hot at vol=0.9: maxAbs=%v", kind, maxAbs(buf))
		}
	}
}

type mockSink struct {
	mu           sync.Mutex
	nonZeroCount int
	writeErr     error
	closed       bool
	onWrite      func()
	onClose      func()
}

func (m *mockSink) Write(pcm []int16) error {
	m.mu.Lock()
	err := m.writeErr
	if err == nil {
		for _, s := range pcm {
			if s != 0 {
				m.nonZeroCount++
				break
			}
		}
	}
	cb := m.onWrite
	m.mu.Unlock()
	if cb != nil {
		cb()
	}
	return err
}

func (m *mockSink) Close() error {
	m.mu.Lock()
	m.closed = true
	cb := m.onClose
	m.mu.Unlock()
	if cb != nil {
		cb()
	}
	return nil
}

func (m *mockSink) stats() (nonZero int, closed bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.nonZeroCount, m.closed
}

func waitCond(t *testing.T, timeout time.Duration, fn func() bool, msg string) {
	t.Helper()
	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		if fn() {
			return
		}
		time.Sleep(2 * time.Millisecond)
	}
	t.Fatalf("timed out waiting for: %s", msg)
}

func TestPlayerPolyphonyIdleSuspendAndReopen(t *testing.T) {
	var (
		mu    sync.Mutex
		sinks []*mockSink
	)

	p := newPlayerWithSink(true, func() (Sink, error) {
		s := &mockSink{}
		mu.Lock()
		sinks = append(sinks, s)
		mu.Unlock()
		return s, nil
	}, 40*time.Millisecond)
	defer func() {
		_ = p.Close()
		_ = p.Close() // idempotent close
	}()

	// Trigger overlapping voices to exercise polyphonic mixing.
	for i := 0; i < 6; i++ {
		p.Play("key", "mechanical", 0.9)
	}
	p.Play("enter", "vintage", 0.85)

	waitCond(t, time.Second, func() bool {
		mu.Lock()
		defer mu.Unlock()
		if len(sinks) == 0 {
			return false
		}
		nz, closed := sinks[0].stats()
		return nz > 0 && closed
	}, "first sink writes non-zero audio and auto-closes on idle")

	// Next keystroke after idle suspend should reopen a fresh sink.
	p.Play("space", "soft", 0.6)

	waitCond(t, time.Second, func() bool {
		mu.Lock()
		defer mu.Unlock()
		if len(sinks) < 2 {
			return false
		}
		nz, closed := sinks[1].stats()
		return nz > 0 && closed
	}, "second sink reopens after idle and plays audio")
}

func TestPlayerRecoversFromWriteError(t *testing.T) {
	var opened atomic.Int32
	var secondSink atomic.Pointer[mockSink]

	p := newPlayerWithSink(true, func() (Sink, error) {
		n := opened.Add(1)
		if n == 1 {
			return &mockSink{writeErr: errors.New("broken pipe")}, nil
		}
		s := &mockSink{}
		secondSink.Store(s)
		return s, nil
	}, 30*time.Millisecond)
	defer func() { _ = p.Close() }()

	p.Play("key", "vintage", 0.7)
	waitCond(t, time.Second, func() bool {
		return opened.Load() == 1
	}, "first failing sink opened")

	time.Sleep(10 * time.Millisecond)
	p.Play("key", "vintage", 0.7)

	waitCond(t, time.Second, func() bool {
		s := secondSink.Load()
		if s == nil {
			return false
		}
		nz, closed := s.stats()
		return nz > 0 && closed
	}, "second sink recovers after write error")
}
