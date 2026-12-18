package game

import (
	"bytes"
	"encoding/binary"
	"math"
	"testing"
)

func TestMidiFreq(t *testing.T) {
	for _, c := range []struct {
		n    int
		want float64 // Hz
	}{{69, 440}, {57, 220}, {81, 880}, {60, 261.6255653}} {
		if got := midiFreq(c.n); math.Abs(got-c.want) > 1e-6*c.want {
			t.Errorf("midiFreq(%d) = %g, want %g", c.n, got, c.want)
		}
	}
}

func TestMusicChords(t *testing.T) {
	if len(musicChords) == 0 {
		t.Fatal("musicChords is empty")
	}
	dorian := map[int]bool{0: true, 2: true, 4: true, 5: true, 7: true, 9: true, 11: true}
	for i, chord := range musicChords {
		if len(chord) != len(musicChords[0]) {
			t.Errorf("chord %d: length %d, want %d", i, len(chord), len(musicChords[0]))
			continue
		}
		for j, note := range chord {
			if note < 48 || note > 72 {
				t.Errorf("chord %d, voice %d: note %d out of range 48..72", i, j, note)
			}
			if !dorian[note%12] {
				t.Errorf("chord %d, voice %d: note %d not in D dorian", i, j, note)
			}
			if j > 0 && note < chord[j-1]+2 {
				t.Errorf("chord %d: voice %d note %d less than 2 semitones above %d", i, j, note, chord[j-1])
			}
		}
		next := musicChords[(i+1)%len(musicChords)]
		for j := range min(len(chord), len(next)) {
			if d := abs(chord[j] - next[j]); d > 5 {
				t.Errorf("chord %d to next, voice %d: moves %d semitones, max 5", i, j, d)
			}
		}
	}
}

func abs(x int) int { return max(x, -x) }

// renderMusic returns the first n stereo frames of the music for seed.
func renderMusic(seed uint64, n int) []byte {
	b := make([]byte, 8*n)
	newMusicSynth(seed).Read(b)
	return b
}

func TestMusicSynth(t *testing.T) {
	if testing.Short() {
		t.Skip("slow")
	}
	const secs = 90 // several chord changes and bells
	b := renderMusic(1, secs*musicRate)
	if !bytes.Equal(b[:8*musicRate], renderMusic(1, musicRate)) {
		t.Error("same seed gives different music")
	}
	if bytes.Equal(b[:8*20*musicRate], renderMusic(2, 20*musicRate)) {
		t.Error("different seeds give the same music")
	}
	var peak, sum, maxStep, prev float64
	for i := 0; i < len(b); i += 4 {
		v := float64(math.Float32frombits(binary.LittleEndian.Uint32(b[i:])))
		if math.IsNaN(v) || math.IsInf(v, 0) {
			t.Fatalf("sample %d is %g", i/4, v)
		}
		peak = max(peak, math.Abs(v))
		sum += v * v
		if i >= 8 {
			maxStep = max(maxStep, math.Abs(v-prev))
		}
		prev = v
	}
	rms := math.Sqrt(sum / float64(len(b)/4))
	// Quiet but audible, with headroom, and no clicks (a jump between
	// neighbouring samples; prev alternates channels, so this is loose).
	if rms < 0.02 || rms > 0.2 || peak > 0.6 {
		t.Errorf("rms %.3f, peak %.3f; want rms 0.02 to 0.2, peak at most 0.6", rms, peak)
	}
	if maxStep > 0.5 {
		t.Errorf("largest sample step %.3f", maxStep)
	}
}

func TestMusicReadWholeFrames(t *testing.T) {
	n, err := newMusicSynth(1).Read(make([]byte, 21))
	if n != 16 || err != nil {
		t.Errorf("Read(21 bytes) = %d, %v; want 16, nil", n, err)
	}
}
