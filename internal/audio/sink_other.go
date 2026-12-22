//go:build !linux

package audio

import "errors"

func probeNativeAudio() bool {
	return false
}

func openDefaultSink() (Sink, error) {
	return nil, errors.New("native audio not used on this platform")
}
