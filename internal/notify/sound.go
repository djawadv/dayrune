package notify

import (
	"bytes"
	"encoding/binary"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sync"
)

var (
	chimeOnce sync.Once
	chimePath string
)

// PlayChime plays a gentle 3-note completion chime using the OS audio player.
func PlayChime() {
	go func() {
		path := ensureChimeWAV()
		if path == "" {
			return
		}
		switch runtime.GOOS {
		case "linux":
			for _, bin := range []string{"pw-play", "paplay", "aplay"} {
				if p, err := exec.LookPath(bin); err == nil {
					if exec.Command(p, path).Run() == nil {
						return
					}
				}
			}
		case "darwin":
			_ = exec.Command("afplay", path).Run()
		case "windows":
			ps := `(New-Object Media.SoundPlayer "` + path + `").PlaySync()`
			_ = exec.Command("powershell", "-NoProfile", "-Command", ps).Run()
		}
	}()
}

func ensureChimeWAV() string {
	chimeOnce.Do(func() {
		p := filepath.Join(os.TempDir(), "dayrune-chime.wav")
		data := generateChimeWAV()
		if err := os.WriteFile(p, data, 0o644); err == nil {
			chimePath = p
		}
	})
	return chimePath
}

func generateChimeWAV() []byte {
	const sampleRate = 44100
	const durationSec = 1.1
	numSamples := int(sampleRate * durationSec)
	notes := []struct {
		freq  float64
		start float64
	}{
		{523.25, 0.00}, // C5
		{659.25, 0.11}, // E5
		{783.99, 0.22}, // G5
	}

	pcm := make([]int16, numSamples)
	for i := 0; i < numSamples; i++ {
		t := float64(i) / sampleRate
		var sum float64
		for _, n := range notes {
			dt := t - n.start
			if dt < 0 {
				continue
			}
			// 15ms attack, exponential decay
			env := math.Exp(-dt * 4.5)
			if dt < 0.015 {
				env *= dt / 0.015
			}
			sum += 0.28 * env * math.Sin(2*math.Pi*n.freq*dt)
		}
		if sum > 0.98 {
			sum = 0.98
		} else if sum < -0.98 {
			sum = -0.98
		}
		pcm[i] = int16(sum * 32767)
	}

	var buf bytes.Buffer
	dataSize := uint32(numSamples * 2)
	buf.WriteString("RIFF")
	_ = binary.Write(&buf, binary.LittleEndian, uint32(36+dataSize))
	buf.WriteString("WAVEfmt ")
	_ = binary.Write(&buf, binary.LittleEndian, uint32(16))
	_ = binary.Write(&buf, binary.LittleEndian, uint16(1))
	_ = binary.Write(&buf, binary.LittleEndian, uint16(1))
	_ = binary.Write(&buf, binary.LittleEndian, uint32(sampleRate))
	_ = binary.Write(&buf, binary.LittleEndian, uint32(sampleRate*2))
	_ = binary.Write(&buf, binary.LittleEndian, uint16(2))
	_ = binary.Write(&buf, binary.LittleEndian, uint16(16))
	buf.WriteString("data")
	_ = binary.Write(&buf, binary.LittleEndian, dataSize)
	_ = binary.Write(&buf, binary.LittleEndian, pcm)
	return buf.Bytes()
}
