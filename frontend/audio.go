package frontend

import (
	"embed"
	"io"
	"sync"
	"time"

	"github.com/gopxl/beep/v2"
	"github.com/gopxl/beep/v2/speaker"
	"github.com/gopxl/beep/v2/vorbis"
)

//go:embed assets/*.ogg
var audioAssets embed.FS

// SoundType represents different sound effects
type SoundType int

const (
	SoundGobble        SoundType = iota // Star collected
	SoundFillUp                         // Energy filling up
	SoundRunDown                        // Energy running low
	SoundLeaveBase                      // Player leaving home base
	SoundArriveBase                     // Player arriving at home base
	SoundRoundComplete                  // Round completed
	SoundGameOver                       // Game over
)

// AudioManager handles all sound effects
type AudioManager struct {
	initialized bool
	buffers     map[SoundType]*beep.Buffer
	sampleRate  beep.SampleRate
	mu          sync.Mutex
}

// NewAudioManager creates and initializes the audio manager
func NewAudioManager() *AudioManager {
	am := &AudioManager{
		buffers: make(map[SoundType]*beep.Buffer),
	}
	go am.initialize()
	return am
}

// initialize loads all sound files (runs in background)
func (am *AudioManager) initialize() {
	am.mu.Lock()
	defer am.mu.Unlock()

	// Sound file mappings
	sounds := map[SoundType]string{
		SoundGobble:        "assets/gobble.ogg",
		SoundFillUp:        "assets/fill-up.ogg",
		SoundRunDown:       "assets/run-down.ogg",
		SoundLeaveBase:     "assets/leave_base_whoosh.ogg",
		SoundArriveBase:    "assets/arrive_base_chime.ogg",
		SoundRoundComplete: "assets/round_complete.ogg",
		SoundGameOver:      "assets/game_over.ogg",
	}

	// Load first sound to get sample rate
	var targetSampleRate beep.SampleRate
	for _, path := range sounds {
		f, err := audioAssets.Open(path)
		if err != nil {
			continue
		}
		streamer, format, err := vorbis.Decode(f.(io.ReadCloser))
		if err != nil {
			f.Close()
			continue
		}
		targetSampleRate = format.SampleRate
		streamer.Close()
		break
	}

	if targetSampleRate == 0 {
		return // No sounds loaded
	}

	// Initialize speaker
	err := speaker.Init(targetSampleRate, targetSampleRate.N(time.Second/10))
	if err != nil {
		return
	}
	am.sampleRate = targetSampleRate

	// Load all sounds into buffers
	for soundType, path := range sounds {
		f, err := audioAssets.Open(path)
		if err != nil {
			continue
		}

		streamer, format, err := vorbis.Decode(f.(io.ReadCloser))
		if err != nil {
			f.Close()
			continue
		}

		// Resample if necessary
		var finalStreamer beep.Streamer = streamer
		if format.SampleRate != targetSampleRate {
			finalStreamer = beep.Resample(4, format.SampleRate, targetSampleRate, streamer)
		}

		// Buffer the sound for quick playback
		buffer := beep.NewBuffer(beep.Format{
			SampleRate:  targetSampleRate,
			NumChannels: 2,
			Precision:   2,
		})
		buffer.Append(finalStreamer)
		streamer.Close()

		am.buffers[soundType] = buffer
	}

	am.initialized = true
}

// Play plays a sound effect (non-blocking)
func (am *AudioManager) Play(sound SoundType) {
	am.mu.Lock()
	if !am.initialized {
		am.mu.Unlock()
		return
	}
	buffer, ok := am.buffers[sound]
	am.mu.Unlock()

	if !ok || buffer == nil {
		return
	}

	streamer := buffer.Streamer(0, buffer.Len())
	speaker.Play(streamer)
}

// PlayIfReady plays a sound only if the audio system is ready
func (am *AudioManager) PlayIfReady(sound SoundType) {
	am.Play(sound)
}

// Close cleans up audio resources
func (am *AudioManager) Close() {
	speaker.Close()
}
