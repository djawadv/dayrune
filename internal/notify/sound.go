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
	"time"
)

var (
	chimeOnce sync.Once
	chimePath string

	loopMu     sync.Mutex
	loopStopCh chan struct{}
	activeCmd  *exec.Cmd
)

// StartChimeLoop plays the completion chime repeatedly until StopChimeLoop is called.
func StartChimeLoop() {
	StopChimeLoop()

	path := ensureChimeWAV()
	if path == "" {
		return
	}

	loopMu.Lock()
	stopCh := make(chan struct{})
	loopStopCh = stopCh
	loopMu.Unlock()

	go func() {
		for i := 0; i < 60; i++ {
			select {
			case <-stopCh:
				return
			default:
			}

			playOnce(path, stopCh)

			select {
			case <-stopCh:
				return
			case <-time.After(450 * time.Millisecond):
			}
		}
	}()
}

// StopChimeLoop stops any currently looping completion chime immediately.
func StopChimeLoop() {
	loopMu.Lock()
	if loopStopCh != nil {
		close(loopStopCh)
		loopStopCh = nil
	}
	if activeCmd != nil && activeCmd.Process != nil {
		_ = activeCmd.Process.Kill()
		activeCmd = nil
	}
	loopMu.Unlock()
}

func playOnce(path string, stopCh <-chan struct{}) {
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "linux":
		for _, bin := range []string{"pw-play", "paplay", "aplay"} {
			if p, err := exec.LookPath(bin); err == nil {
				cmd = exec.Command(p, path)
				break
			}
		}
	case "darwin":
		cmd = exec.Command("afplay", path)
	case "windows":
		ps := `(New-Object Media.SoundPlayer "` + path + `").PlaySync()`
		cmd = exec.Command("powershell", "-NoProfile", "-Command", ps)
	}
	if cmd == nil {
		return
	}

	loopMu.Lock()
	select {
	case <-stopCh:
		loopMu.Unlock()
		return
	default:
	}
	if err := cmd.Start(); err != nil {
		loopMu.Unlock()
		return
	}
	activeCmd = cmd
	loopMu.Unlock()

	_ = cmd.Wait()

	loopMu.Lock()
	if activeCmd == cmd {
		activeCmd = nil
	}
	loopMu.Unlock()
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
