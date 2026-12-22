//go:build linux && !cgo

package audio

func probeNativeAudio() bool {
	return hasPipePlayer()
}

func openDefaultSink() (Sink, error) {
	return openPipeSink()
}
