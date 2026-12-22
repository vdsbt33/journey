package audio

import (
	"math"
	"math/rand/v2"
	"strconv"
	"strings"
)

const (
	// SampleRate is the mono PCM output sample rate in Hz.
	SampleRate = 44100
	// chunkFrames is the mixer block size (~5.8 ms at 44.1 kHz).
	chunkFrames = 256
)

type keyVoice struct {
	strikeDelay     float64
	tapFreqScale    float64
	impactFreqScale float64
	bodyFreqScale   float64
	combDelay       float64
	escapementDelay float64
}

func hashFloat(variant, salt int) float64 {
	x := uint32(variant)*0x9e3779b1 + uint32(salt)*0x85ebca77 + 0x27d4eb2f
	x ^= x >> 16
	x *= 0x7feb352d
	x ^= x >> 15
	x *= 0x846ca68b
	x ^= x >> 16
	return (float64(x&0xffff)/32767.5 - 1.0)
}

func makeKeyVoice(row, edge, variant int) keyVoice {
	if row < 0 {
		row = 0
	} else if row > 3 {
		row = 3
	}
	if edge < 0 {
		edge = 0
	} else if edge > 4 {
		edge = 4
	}
	if variant < 0 {
		variant = 0
	} else if variant > 31 {
		variant = 31
	}

	h1 := hashFloat(variant, 1)
	h2 := hashFloat(variant, 2)
	h3 := hashFloat(variant, 3)
	h4 := hashFloat(variant, 4)
	h6 := hashFloat(variant, 6)

	return keyVoice{
		strikeDelay:     0.0025 + float64(edge)*0.0004 + float64(3-row)*0.00018,
		tapFreqScale:    1.0 + 0.14*h1 + float64(row-1)*0.035,
		impactFreqScale: 1.0 + 0.13*h2 + float64(edge-2)*0.025,
		bodyFreqScale:   1.0 + 0.12*h3 - float64(edge-2)*0.02,
		combDelay:       0.00040 + (h4*0.5+0.5)*0.00038 + float64(edge)*0.000025,
		escapementDelay: 0.012 + float64(edge)*0.0005 + (h6*0.5+0.5)*0.0035,
	}
}

func parseKindAndKey(kind string, rng *rand.Rand) (string, keyVoice, bool) {
	switch kind {
	case "enter", "space", "backspace":
		return kind, keyVoice{}, true
	case "key":
		return "key", makeKeyVoice(rng.IntN(4), rng.IntN(5), rng.IntN(32)), true
	}
	if strings.HasPrefix(kind, "key:") {
		token := strings.TrimPrefix(kind, "key:")
		parts := strings.Split(token, ".")
		if len(parts) == 3 {
			row, err1 := strconv.Atoi(parts[0])
			edge, err2 := strconv.Atoi(parts[1])
			variant, err3 := strconv.Atoi(parts[2])
			if err1 == nil && err2 == nil && err3 == nil &&
				row >= 0 && row <= 3 && edge >= 0 && edge <= 4 && variant >= 0 && variant <= 31 {
				return "key", makeKeyVoice(row, edge, variant), true
			}
		}
		return "key", makeKeyVoice(rng.IntN(4), rng.IntN(5), rng.IntN(32)), true
	}
	return "", keyVoice{}, false
}

func jitter(rng *rand.Rand, spread float64) float64 {
	return 1 + (rng.Float64()*2-1)*spread
}

func clampFreq(freq float64) float64 {
	if freq < 20 {
		return 20
	}
	maxFreq := SampleRate * 0.45
	if freq > maxFreq {
		return maxFreq
	}
	return freq
}

func envelope(t, attack, dur, gainPeak float64) float64 {
	const floor = 0.0001
	if t < 0 || t >= dur {
		return 0
	}
	if attack > 0 && t < attack {
		return floor + (gainPeak-floor)*(t/attack)
	}
	decayDur := dur - attack
	if decayDur <= 0 {
		return gainPeak
	}
	frac := (t - attack) / decayDur
	if frac < 0 {
		frac = 0
	} else if frac > 1 {
		frac = 1
	}
	if gainPeak <= floor {
		return floor
	}
	return gainPeak * math.Pow(floor/gainPeak, frac)
}

func mixNoiseBurst(dst []float32, startSec, durSec, freq, q, gainPeak float64, rng *rand.Rand) {
	mixNoiseBurstAttack(dst, startSec, durSec, 0.0025, freq, q, gainPeak, rng)
}

func mixNoiseBurstAttack(dst []float32, startSec, durSec, attackSec, freq, q, gainPeak float64, rng *rand.Rand) {
	if durSec <= 0 || gainPeak <= 0 || q <= 0 {
		return
	}
	startIdx := int(math.Round(startSec * SampleRate))
	if startIdx < 0 {
		startIdx = 0
	}
	totalSamples := int(math.Ceil((durSec + 0.01) * SampleRate))
	if startIdx >= len(dst) {
		return
	}
	endIdx := startIdx + totalSamples
	if endIdx > len(dst) {
		endIdx = len(dst)
	}

	// 2nd-order RBJ constant-0dB-peak bandpass biquad filter.
	f := clampFreq(freq)
	w0 := 2 * math.Pi * f / SampleRate
	alpha := math.Sin(w0) / (2 * q)
	invA0 := 1 / (1 + alpha)
	b0 := alpha * invA0
	b2 := -alpha * invA0
	a1 := -2 * math.Cos(w0) * invA0
	a2 := (1 - alpha) * invA0

	var x1, x2, y1, y2 float64

	for i := startIdx; i < endIdx; i++ {
		t := float64(i-startIdx) / SampleRate
		x0 := rng.Float64()*2 - 1
		y0 := b0*x0 + b2*x2 - a1*y1 - a2*y2
		x2, x1 = x1, x0
		y2, y1 = y1, y0

		env := envelope(t, attackSec, durSec, gainPeak)
		dst[i] += float32(y0 * env)
	}
}

func mixNoiseSweep(dst []float32, startSec, durSec, attackSec, freqStart, freqEnd, q, gainPeak, modHz, modDepth float64, rng *rand.Rand) {
	if durSec <= 0 || gainPeak <= 0 || q <= 0 {
		return
	}
	startIdx := int(math.Round(startSec * SampleRate))
	if startIdx < 0 {
		startIdx = 0
	}
	totalSamples := int(math.Ceil((durSec + 0.01) * SampleRate))
	if startIdx >= len(dst) {
		return
	}
	endIdx := startIdx + totalSamples
	if endIdx > len(dst) {
		endIdx = len(dst)
	}

	f0 := clampFreq(freqStart)
	f1 := clampFreq(freqEnd)
	ratio := f1 / f0

	var x1, x2, y1, y2 float64
	var b0, b2, a1, a2 float64

	for i := startIdx; i < endIdx; i++ {
		idx := i - startIdx
		t := float64(idx) / SampleRate
		if idx%8 == 0 {
			frac := t / durSec
			if frac > 1 {
				frac = 1
			}
			f := clampFreq(f0 * math.Pow(ratio, frac))
			w0 := 2 * math.Pi * f / SampleRate
			alpha := math.Sin(w0) / (2 * q)
			invA0 := 1 / (1 + alpha)
			b0 = alpha * invA0
			b2 = -alpha * invA0
			a1 = -2 * math.Cos(w0) * invA0
			a2 = (1 - alpha) * invA0
		}

		x0 := rng.Float64()*2 - 1
		y0 := b0*x0 + b2*x2 - a1*y1 - a2*y2
		x2, x1 = x1, x0
		y2, y1 = y1, y0

		env := envelope(t, attackSec, durSec, gainPeak)
		if modHz > 0 && modDepth > 0 {
			env *= 1.0 - modDepth*0.5*(1.0-math.Cos(2*math.Pi*modHz*t))
		}
		dst[i] += float32(y0 * env)
	}
}

func mixTone(dst []float32, wave string, startSec, durSec, freqStart, freqEnd, gainPeak float64) {
	if durSec <= 0 || gainPeak <= 0 {
		return
	}
	startIdx := int(math.Round(startSec * SampleRate))
	if startIdx < 0 {
		startIdx = 0
	}
	totalSamples := int(math.Ceil((durSec + 0.01) * SampleRate))
	if startIdx >= len(dst) {
		return
	}
	endIdx := startIdx + totalSamples
	if endIdx > len(dst) {
		endIdx = len(dst)
	}

	if freqEnd < 40 {
		freqEnd = 40
	}
	if freqStart < 40 {
		freqStart = 40
	}
	ratio := freqEnd / freqStart
	const attack = 0.002

	var phase float64
	for i := startIdx; i < endIdx; i++ {
		t := float64(i-startIdx) / SampleRate
		frac := t / durSec
		if frac > 1 {
			frac = 1
		}
		freq := freqStart * math.Pow(ratio, frac)

		var sample float64
		if wave == "triangle" {
			sample = 4*math.Abs(phase-0.5) - 1
		} else {
			sample = math.Sin(2 * math.Pi * phase)
		}

		env := envelope(t, attack, durSec, gainPeak)
		dst[i] += float32(sample * env)

		phase += freq / SampleRate
		if phase >= 1 {
			phase -= math.Floor(phase)
		}
	}
}

func mixHighpassBurst(dst []float32, startSec, durSec, attackSec, freq, q, gainPeak float64, rng *rand.Rand) {
	if durSec <= 0 || gainPeak <= 0 || q <= 0 {
		return
	}
	startIdx := int(math.Round(startSec * SampleRate))
	if startIdx < 0 {
		startIdx = 0
	}
	totalSamples := int(math.Ceil((durSec + 0.01) * SampleRate))
	if startIdx >= len(dst) {
		return
	}
	endIdx := startIdx + totalSamples
	if endIdx > len(dst) {
		endIdx = len(dst)
	}

	// 2nd-order RBJ high-pass biquad filter.
	f := clampFreq(freq)
	w0 := 2 * math.Pi * f / SampleRate
	cosW := math.Cos(w0)
	alpha := math.Sin(w0) / (2 * q)
	invA0 := 1 / (1 + alpha)
	b0 := (1 + cosW) * 0.5 * invA0
	b1 := -(1 + cosW) * invA0
	b2 := b0
	a1 := -2 * cosW * invA0
	a2 := (1 - alpha) * invA0

	var x1, x2, y1, y2 float64
	for i := startIdx; i < endIdx; i++ {
		t := float64(i-startIdx) / SampleRate
		x0 := rng.Float64()*2 - 1
		y0 := b0*x0 + b1*x1 + b2*x2 - a1*y1 - a2*y2
		x2, x1 = x1, x0
		y2, y1 = y1, y0

		env := envelope(t, attackSec, durSec, gainPeak)
		dst[i] += float32(y0 * env)
	}
}

func mixCombSnap(dst []float32, startSec, durSec, attackSec, freq, q, gainPeak, delaySec, feedback, lpFreq float64, rng *rand.Rand) {
	if durSec <= 0 || gainPeak <= 0 || q <= 0 {
		return
	}
	startIdx := int(math.Round(startSec * SampleRate))
	if startIdx < 0 {
		startIdx = 0
	}
	totalSamples := int(math.Ceil((durSec + 0.015) * SampleRate))
	if startIdx >= len(dst) {
		return
	}
	endIdx := startIdx + totalSamples
	if endIdx > len(dst) {
		endIdx = len(dst)
	}

	// 2nd-order RBJ high-pass biquad filter for the crisp impact burst.
	f := clampFreq(freq)
	w0 := 2 * math.Pi * f / SampleRate
	cosW := math.Cos(w0)
	alpha := math.Sin(w0) / (2 * q)
	invA0 := 1 / (1 + alpha)
	b0 := (1 + cosW) * 0.5 * invA0
	b1 := -(1 + cosW) * invA0
	b2 := b0
	a1 := -2 * cosW * invA0
	a2 := (1 - alpha) * invA0

	delaySamples := int(math.Round(delaySec * SampleRate))
	if delaySamples < 4 {
		delaySamples = 4
	}
	delayLine := make([]float64, delaySamples)
	lpAlpha := 1 - math.Exp(-2*math.Pi*clampFreq(lpFreq)/SampleRate)

	var x1, x2, y1, y2 float64
	var lpState float64
	pos := 0

	for i := startIdx; i < endIdx; i++ {
		t := float64(i-startIdx) / SampleRate
		x0 := rng.Float64()*2 - 1
		y0 := b0*x0 + b1*x1 + b2*x2 - a1*y1 - a2*y2
		x2, x1 = x1, x0
		y2, y1 = y1, y0

		in := y0 * envelope(t, attackSec, durSec, gainPeak)
		delayed := delayLine[pos]
		lpState += lpAlpha * (delayed - lpState)
		out := in + feedback*lpState
		delayLine[pos] = out
		pos++
		if pos >= delaySamples {
			pos = 0
		}
		dst[i] += float32(out)
	}
}

func applyDeskAir(buf []float32) {
	if len(buf) == 0 {
		return
	}
	soft := make([]float32, len(buf))
	alpha := 1 - math.Exp(-2*math.Pi*4200.0/SampleRate)
	var lp float64
	for i, s := range buf {
		lp += alpha * (float64(s) - lp)
		soft[i] = float32(lp)
	}

	d1 := int(math.Round(0.0055 * SampleRate))
	d2 := int(math.Round(0.0125 * SampleRate))
	for i := d1; i < len(buf); i++ {
		buf[i] += soft[i-d1] * 0.15
	}
	for i := d2; i < len(buf); i++ {
		buf[i] += soft[i-d2] * 0.075
	}
}

func applyHighpass(buf []float32, cutoffHz float64) {
	if len(buf) == 0 {
		return
	}
	f := clampFreq(cutoffHz)
	w0 := 2 * math.Pi * f / SampleRate
	cosW := math.Cos(w0)
	alpha := math.Sin(w0) / (2 * 0.7071)
	invA0 := 1 / (1 + alpha)
	b0 := (1 + cosW) * 0.5 * invA0
	b1 := -(1 + cosW) * invA0
	b2 := b0
	a1 := -2 * cosW * invA0
	a2 := (1 - alpha) * invA0

	var x1, x2, y1, y2 float64
	for i, s := range buf {
		x0 := float64(s)
		y0 := b0*x0 + b1*x1 + b2*x2 - a1*y1 - a2*y2
		x2, x1 = x1, x0
		y2, y1 = y1, y0
		buf[i] = float32(y0)
	}
}

func applyLowpass(buf []float32, cutoffHz float64) {
	if len(buf) == 0 {
		return
	}
	f := clampFreq(cutoffHz)
	w0 := 2 * math.Pi * f / SampleRate
	cosW := math.Cos(w0)
	alpha := math.Sin(w0) / (2 * 0.7071)
	invA0 := 1 / (1 + alpha)
	b0 := (1 - cosW) * 0.5 * invA0
	b1 := (1 - cosW) * invA0
	b2 := b0
	a1 := -2 * cosW * invA0
	a2 := (1 - alpha) * invA0

	var x1, x2, y1, y2 float64
	for i, s := range buf {
		x0 := float64(s)
		y0 := b0*x0 + b1*x1 + b2*x2 - a1*y1 - a2*y2
		x2, x1 = x1, x0
		y2, y1 = y1, y0
		buf[i] = float32(y0)
	}
}

// Synthesize renders a single typewriter sound event into mono float32 PCM samples.
// Returns nil for ignored/unknown kinds or non-positive volume.
func Synthesize(kind, profile string, volume float64, rng *rand.Rand) []float32 {
	if volume < 0 {
		volume = 0
	} else if volume > 1 {
		volume = 1
	}
	if volume <= 0.001 {
		return nil
	}

	if rng == nil {
		rng = rand.New(rand.NewPCG(rand.Uint64(), rand.Uint64()))
	}

	baseKind, voice, ok := parseKindAndKey(kind, rng)
	if !ok {
		return nil
	}

	j := jitter(rng, 0.07)
	g := volume * jitter(rng, 0.09)

	switch baseKind {
	case "enter":
		const totalSec = 0.215
		buf := make([]float32, int(math.Ceil(totalSec*SampleRate)))

		// 3-stage mechanical carriage return: lever + platen ratchet -> rail zip -> margin stop clunk.
		switch profile {
		case "mechanical":
			mixTone(buf, "triangle", 0, 0.020, 230*j, 105, 0.15*g)
			mixNoiseBurstAttack(buf, 0.000, 0.009, 0.0006, 2900*j, 2.8, 0.18*g, rng)
			mixNoiseBurstAttack(buf, 0.011, 0.009, 0.0006, 3300*j, 2.8, 0.22*g, rng)
			mixNoiseBurstAttack(buf, 0.022, 0.009, 0.0006, 3050*j, 2.8, 0.17*g, rng)

			mixNoiseSweep(buf, 0.020, 0.112, 0.018, 1800*j, 3200*j, 2.2, 0.18*g, 82*j, 0.28, rng)

			mixTone(buf, "triangle", 0.128, 0.046, 195*j, 64, 0.24*g)
			mixNoiseBurstAttack(buf, 0.128, 0.036, 0.0008, 1250*j, 1.6, 0.24*g, rng)
			mixNoiseBurstAttack(buf, 0.144, 0.014, 0.0007, 2600*j, 2.3, 0.14*g, rng)

		case "soft":
			mixTone(buf, "sine", 0, 0.024, 155*j, 72, 0.10*g)
			mixNoiseBurstAttack(buf, 0.000, 0.011, 0.0012, 1200*j, 1.8, 0.10*g, rng)
			mixNoiseBurstAttack(buf, 0.013, 0.011, 0.0012, 1380*j, 1.8, 0.12*g, rng)
			mixNoiseBurstAttack(buf, 0.026, 0.011, 0.0012, 1280*j, 1.8, 0.09*g, rng)

			mixNoiseSweep(buf, 0.024, 0.114, 0.024, 850*j, 1450*j, 1.4, 0.10*g, 62*j, 0.20, rng)

			mixTone(buf, "sine", 0.134, 0.048, 135*j, 48, 0.15*g)
			mixNoiseBurstAttack(buf, 0.134, 0.036, 0.0015, 560*j, 1.1, 0.14*g, rng)
			mixNoiseBurstAttack(buf, 0.150, 0.015, 0.0012, 1050*j, 1.5, 0.07*g, rng)

		default: // vintage (pure acoustic foley — zero oscillators)
			// 1. Return lever snap + 3 dry platen ratchet clicks
			mixCombSnap(buf, 0, 0.0075, 0.00028, 2150*j, 0.85, 0.25*g, 0.00062, 0.28, 3800, rng)
			mixNoiseBurstAttack(buf, 0, 0.012, 0.00035, 760*j, 1.2, 0.27*g, rng)
			mixNoiseBurstAttack(buf, 0.008, 0.006, 0.0003, 2100*j, 2.0, 0.17*g, rng)
			mixNoiseBurstAttack(buf, 0.017, 0.006, 0.0003, 2450*j, 2.0, 0.20*g, rng)
			mixNoiseBurstAttack(buf, 0.026, 0.006, 0.0003, 2250*j, 2.0, 0.16*g, rng)

			// 2. Airy carriage rail zip
			mixNoiseSweep(buf, 0.020, 0.105, 0.016, 1450*j, 2750*j, 1.6, 0.19*g, 85*j, 0.30, rng)

			// 3. Dry mechanical margin-stop clack-thuk
			mixNoiseBurstAttack(buf, 0.125, 0.020, 0.0004, 540*j, 1.15, 0.42*g, rng)
			mixCombSnap(buf, 0.125, 0.009, 0.0003, 1700*j, 0.85, 0.26*g, 0.00072, 0.30, 3500, rng)
			mixNoiseBurstAttack(buf, 0.139, 0.008, 0.00035, 2300*j, 1.8, 0.14*g, rng)

			applyDeskAir(buf)
			applyHighpass(buf, 190)
			applyLowpass(buf, 4400)
		}
		return buf

	case "space":
		switch profile {
		case "soft":
			buf := make([]float32, int(math.Ceil(0.065*SampleRate)))
			mixNoiseBurst(buf, 0, 0.032, 680*j, 1.1, 0.12*g, rng)
			mixTone(buf, "sine", 0, 0.038, 130*j, 62, 0.16*g)
			return buf
		case "mechanical":
			buf := make([]float32, int(math.Ceil(0.065*SampleRate)))
			mixNoiseBurst(buf, 0, 0.034, 1500*j, 1.9, 0.22*g, rng)
			mixTone(buf, "triangle", 0, 0.04, 185*j, 75, 0.22*g)
			return buf
		default: // vintage (pure acoustic foley — zero oscillators)
			buf := make([]float32, int(math.Ceil(0.076*SampleRate)))
			mixCombSnap(buf, 0, 0.0075, 0.00028, 1850*j, 0.85, 0.23*g, 0.00075, 0.28, 3400, rng)
			mixNoiseBurstAttack(buf, 0.001, 0.018, 0.00035, 520*j, 1.15, 0.42*g, rng)
			mixNoiseBurstAttack(buf, 0.001, 0.011, 0.0003, 1100*j, 1.3, 0.24*g, rng)
			mixNoiseBurstAttack(buf, 0.010, 0.006, 0.0003, 2450*j, 1.8, 0.12*g, rng)
			mixNoiseBurstAttack(buf, 0.028, 0.009, 0.0005, 860*j, 1.3, 0.14*g, rng)
			applyDeskAir(buf)
			applyHighpass(buf, 190)
			applyLowpass(buf, 3800)
			return buf
		}

	case "backspace":
		switch profile {
		case "soft":
			buf := make([]float32, int(math.Ceil(0.04*SampleRate)))
			mixNoiseBurst(buf, 0, 0.02, 1200*j, 1.5, 0.09*g, rng)
			mixTone(buf, "sine", 0, 0.022, 180*j, 95, 0.1*g)
			return buf
		case "mechanical":
			buf := make([]float32, int(math.Ceil(0.04*SampleRate)))
			mixNoiseBurst(buf, 0, 0.022, 2700*j, 2.2, 0.16*g, rng)
			mixTone(buf, "triangle", 0, 0.02, 240*j, 110, 0.14*g)
			return buf
		default: // vintage (pure acoustic foley — zero oscillators)
			buf := make([]float32, int(math.Ceil(0.064*SampleRate)))
			mixCombSnap(buf, 0, 0.006, 0.00028, 2400*j, 0.85, 0.24*g, 0.00052, 0.28, 3800, rng)
			mixNoiseBurstAttack(buf, 0.005, 0.012, 0.0003, 940*j, 1.25, 0.33*g, rng)
			mixNoiseBurstAttack(buf, 0.015, 0.006, 0.0003, 2550*j, 1.9, 0.13*g, rng)
			applyDeskAir(buf)
			applyHighpass(buf, 240)
			applyLowpass(buf, 4200)
			return buf
		}

	default: // key
		switch profile {
		case "soft":
			buf := make([]float32, int(math.Ceil(0.045*SampleRate)))
			impactScale := 1.0 + 0.4*(voice.impactFreqScale-1.0)
			bodyScale := 1.0 + 0.4*(voice.bodyFreqScale-1.0)
			mixNoiseBurst(buf, 0, 0.024, 1450*impactScale*j, 1.3, 0.1*g, rng)
			mixTone(buf, "sine", 0, 0.026, 200*bodyScale*j, 95, 0.11*g)
			return buf
		case "mechanical":
			buf := make([]float32, int(math.Ceil(0.045*SampleRate)))
			impactScale := 1.0 + 0.4*(voice.impactFreqScale-1.0)
			bodyScale := 1.0 + 0.4*(voice.bodyFreqScale-1.0)
			mixNoiseBurst(buf, 0, 0.022, 3400*impactScale*j, 2.6, 0.24*g, rng)
			mixTone(buf, "triangle", 0, 0.02, 310*bodyScale*j, 125, 0.18*g)
			return buf
		default: // vintage (pure acoustic foley — zero oscillators, per-key comb & timbre)
			hj := jitter(rng, 0.04)
			hg := volume * jitter(rng, 0.08)
			buf := make([]float32, int(math.Ceil(0.062*SampleRate)))

			// 1. Pre-strike keycap contact
			mixHighpassBurst(buf, 0, 0.0035, 0.00025, 2900*voice.tapFreqScale*hj, 0.75, 0.10*hg, rng)

			// 2. Main platen strike
			ts := voice.strikeDelay
			mixCombSnap(buf, ts, 0.007, 0.00028, 2100*voice.impactFreqScale*hj, 0.85, 0.29*hg, voice.combDelay, 0.30, 3800, rng)
			mixNoiseBurstAttack(buf, ts, 0.011, 0.0003, 940*voice.bodyFreqScale*hj, 1.2, 0.35*hg, rng)
			mixHighpassBurst(buf, ts, 0.0032, 0.00025, 6200*voice.tapFreqScale*hj, 0.75, 0.06*hg, rng)

			// 3. Dry escapement gear tick
			mixNoiseBurstAttack(buf, voice.escapementDelay, 0.006, 0.0003, 2650*voice.tapFreqScale*hj, 1.9, 0.12*hg, rng)

			applyDeskAir(buf)
			applyHighpass(buf, 300)
			applyLowpass(buf, 4600)
			return buf
		}
	}
}
