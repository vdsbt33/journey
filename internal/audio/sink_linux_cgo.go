//go:build linux && cgo

package audio

/*
#cgo LDFLAGS: -ldl
#include <dlfcn.h>
#include <stdint.h>
#include <stddef.h>
#include <stdlib.h>

// PulseAudio Simple API subset (ABI-compatible with libpulse-simple.so.0).
#define JOURNEY_PA_SAMPLE_S16LE 3
#define JOURNEY_PA_STREAM_PLAYBACK 1

typedef struct {
    int32_t format;
    uint32_t rate;
    uint8_t channels;
} journey_pa_sample_spec;

typedef struct {
    uint32_t maxlength;
    uint32_t tlength;
    uint32_t prebuf;
    uint32_t minreq;
    uint32_t fragsize;
} journey_pa_buffer_attr;

typedef void* (*pa_simple_new_fn)(
    const char *server,
    const char *name,
    int dir,
    const char *dev,
    const char *stream_name,
    const journey_pa_sample_spec *ss,
    const void *map,
    const journey_pa_buffer_attr *attr,
    int *error
);
typedef int (*pa_simple_write_fn)(void *s, const void *data, size_t bytes, int *error);
typedef int (*pa_simple_drain_fn)(void *s, int *error);
typedef void (*pa_simple_free_fn)(void *s);

static void *pa_handle = NULL;
static pa_simple_new_fn fn_pa_simple_new = NULL;
static pa_simple_write_fn fn_pa_simple_write = NULL;
static pa_simple_drain_fn fn_pa_simple_drain = NULL;
static pa_simple_free_fn fn_pa_simple_free = NULL;

static int journey_pa_init(void) {
    if (fn_pa_simple_new != NULL) {
        return 1;
    }
    pa_handle = dlopen("libpulse-simple.so.0", RTLD_LAZY | RTLD_LOCAL);
    if (pa_handle == NULL) {
        return 0;
    }
    fn_pa_simple_new = (pa_simple_new_fn)dlsym(pa_handle, "pa_simple_new");
    fn_pa_simple_write = (pa_simple_write_fn)dlsym(pa_handle, "pa_simple_write");
    fn_pa_simple_drain = (pa_simple_drain_fn)dlsym(pa_handle, "pa_simple_drain");
    fn_pa_simple_free = (pa_simple_free_fn)dlsym(pa_handle, "pa_simple_free");
    if (!fn_pa_simple_new || !fn_pa_simple_write || !fn_pa_simple_drain || !fn_pa_simple_free) {
        fn_pa_simple_new = NULL;
        return 0;
    }
    return 1;
}

static void* journey_pa_open(uint32_t rate) {
    if (!fn_pa_simple_new) {
        return NULL;
    }
    journey_pa_sample_spec ss;
    ss.format = JOURNEY_PA_SAMPLE_S16LE;
    ss.rate = rate;
    ss.channels = 1;

    journey_pa_buffer_attr attr;
    attr.maxlength = (uint32_t)-1;
    attr.tlength = 2204;  // ~25 ms mono S16LE at 44100 Hz
    attr.prebuf = 1024;   // ~11.6 ms
    attr.minreq = 512;    // ~5.8 ms
    attr.fragsize = (uint32_t)-1;

    int err = 0;
    return fn_pa_simple_new(
        NULL,
        "Journey",
        JOURNEY_PA_STREAM_PLAYBACK,
        NULL,
        "Typewriter Sound",
        &ss,
        NULL,
        &attr,
        &err
    );
}

static int journey_pa_write(void *s, const int16_t *data, size_t samples) {
    if (!s || !fn_pa_simple_write) {
        return -1;
    }
    int err = 0;
    return fn_pa_simple_write(s, data, samples * sizeof(int16_t), &err);
}

static void journey_pa_close(void *s) {
    if (!s) {
        return;
    }
    int err = 0;
    if (fn_pa_simple_drain) {
        fn_pa_simple_drain(s, &err);
    }
    if (fn_pa_simple_free) {
        fn_pa_simple_free(s);
    }
}

// ALSA PCM API subset (ABI-compatible with libasound.so.2).
#define JOURNEY_SND_PCM_STREAM_PLAYBACK 0
#define JOURNEY_SND_PCM_FORMAT_S16_LE 2
#define JOURNEY_SND_PCM_ACCESS_RW_INTERLEAVED 3

typedef int (*snd_pcm_open_fn)(void **pcm, const char *name, int stream, int mode);
typedef int (*snd_pcm_set_params_fn)(void *pcm, int format, int access, unsigned int channels, unsigned int rate, int soft_resample, unsigned int latency);
typedef long (*snd_pcm_writei_fn)(void *pcm, const void *buffer, unsigned long size);
typedef int (*snd_pcm_recover_fn)(void *pcm, int err, int silent);
typedef int (*snd_pcm_drain_fn)(void *pcm);
typedef int (*snd_pcm_close_fn)(void *pcm);

static void *alsa_handle = NULL;
static snd_pcm_open_fn fn_snd_pcm_open = NULL;
static snd_pcm_set_params_fn fn_snd_pcm_set_params = NULL;
static snd_pcm_writei_fn fn_snd_pcm_writei = NULL;
static snd_pcm_recover_fn fn_snd_pcm_recover = NULL;
static snd_pcm_drain_fn fn_snd_pcm_drain = NULL;
static snd_pcm_close_fn fn_snd_pcm_close = NULL;

static int journey_alsa_init(void) {
    if (fn_snd_pcm_open != NULL) {
        return 1;
    }
    alsa_handle = dlopen("libasound.so.2", RTLD_LAZY | RTLD_LOCAL);
    if (alsa_handle == NULL) {
        return 0;
    }
    fn_snd_pcm_open = (snd_pcm_open_fn)dlsym(alsa_handle, "snd_pcm_open");
    fn_snd_pcm_set_params = (snd_pcm_set_params_fn)dlsym(alsa_handle, "snd_pcm_set_params");
    fn_snd_pcm_writei = (snd_pcm_writei_fn)dlsym(alsa_handle, "snd_pcm_writei");
    fn_snd_pcm_recover = (snd_pcm_recover_fn)dlsym(alsa_handle, "snd_pcm_recover");
    fn_snd_pcm_drain = (snd_pcm_drain_fn)dlsym(alsa_handle, "snd_pcm_drain");
    fn_snd_pcm_close = (snd_pcm_close_fn)dlsym(alsa_handle, "snd_pcm_close");
    if (!fn_snd_pcm_open || !fn_snd_pcm_set_params || !fn_snd_pcm_writei ||
        !fn_snd_pcm_recover || !fn_snd_pcm_drain || !fn_snd_pcm_close) {
        fn_snd_pcm_open = NULL;
        return 0;
    }
    return 1;
}

static void* journey_alsa_open(unsigned int rate) {
    if (!fn_snd_pcm_open) {
        return NULL;
    }
    void *pcm = NULL;
    if (fn_snd_pcm_open(&pcm, "default", JOURNEY_SND_PCM_STREAM_PLAYBACK, 0) < 0) {
        return NULL;
    }
    if (fn_snd_pcm_set_params(
            pcm,
            JOURNEY_SND_PCM_FORMAT_S16_LE,
            JOURNEY_SND_PCM_ACCESS_RW_INTERLEAVED,
            1,
            rate,
            1,
            30000
        ) < 0) {
        fn_snd_pcm_close(pcm);
        return NULL;
    }
    return pcm;
}

static int journey_alsa_write(void *pcm, const int16_t *data, size_t frames) {
    if (!pcm || !fn_snd_pcm_writei) {
        return -1;
    }
    const int16_t *ptr = data;
    size_t remaining = frames;
    while (remaining > 0) {
        long ret = fn_snd_pcm_writei(pcm, ptr, (unsigned long)remaining);
        if (ret < 0) {
            ret = (long)fn_snd_pcm_recover(pcm, (int)ret, 1);
            if (ret < 0) {
                return -1;
            }
            continue;
        }
        ptr += ret;
        remaining -= (size_t)ret;
    }
    return 0;
}

static void journey_alsa_close(void *pcm) {
    if (!pcm) {
        return;
    }
    if (fn_snd_pcm_drain) {
        fn_snd_pcm_drain(pcm);
    }
    if (fn_snd_pcm_close) {
        fn_snd_pcm_close(pcm);
    }
}
*/
import "C"

import (
	"errors"
	"sync"
	"unsafe"
)

var (
	pulseInitOnce sync.Once
	pulseOK       bool

	alsaInitOnce sync.Once
	alsaOK       bool
)

func initPulse() bool {
	pulseInitOnce.Do(func() {
		pulseOK = C.journey_pa_init() != 0
	})
	return pulseOK
}

func initALSA() bool {
	alsaInitOnce.Do(func() {
		alsaOK = C.journey_alsa_init() != 0
	})
	return alsaOK
}

func probeNativeAudio() bool {
	return initPulse() || initALSA() || hasPipePlayer()
}

type pulseSink struct {
	handle unsafe.Pointer
}

func openPulseSink() (Sink, error) {
	if !initPulse() {
		return nil, errors.New("libpulse-simple.so.0 unavailable")
	}
	h := C.journey_pa_open(C.uint32_t(SampleRate))
	if h == nil {
		return nil, errors.New("pa_simple_new failed")
	}
	return &pulseSink{handle: h}, nil
}

func (s *pulseSink) Write(pcm []int16) error {
	if len(pcm) == 0 {
		return nil
	}
	if C.journey_pa_write(s.handle, (*C.int16_t)(unsafe.Pointer(&pcm[0])), C.size_t(len(pcm))) < 0 {
		return errors.New("pa_simple_write failed")
	}
	return nil
}

func (s *pulseSink) Close() error {
	if s.handle != nil {
		C.journey_pa_close(s.handle)
		s.handle = nil
	}
	return nil
}

type alsaSink struct {
	handle unsafe.Pointer
}

func openALSASink() (Sink, error) {
	if !initALSA() {
		return nil, errors.New("libasound.so.2 unavailable")
	}
	h := C.journey_alsa_open(C.uint(SampleRate))
	if h == nil {
		return nil, errors.New("snd_pcm_open failed")
	}
	return &alsaSink{handle: h}, nil
}

func (s *alsaSink) Write(pcm []int16) error {
	if len(pcm) == 0 {
		return nil
	}
	if C.journey_alsa_write(s.handle, (*C.int16_t)(unsafe.Pointer(&pcm[0])), C.size_t(len(pcm))) < 0 {
		return errors.New("snd_pcm_writei failed")
	}
	return nil
}

func (s *alsaSink) Close() error {
	if s.handle != nil {
		C.journey_alsa_close(s.handle)
		s.handle = nil
	}
	return nil
}

func openDefaultSink() (Sink, error) {
	if sink, err := openPulseSink(); err == nil {
		return sink, nil
	}
	if sink, err := openALSASink(); err == nil {
		return sink, nil
	}
	return openPipeSink()
}
