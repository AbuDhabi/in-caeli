package game

import (
	"encoding/binary"
	"math"
	"math/rand/v2"
)

// The background music is synthesized while it plays: slow pad chords over a
// low drone, with sparse bell notes through a stereo echo. It never loops
// exactly, because the bells and chord lengths come from a random source.
// See docs/architecture.md#audio.

const musicRate = 44100 // samples per second

// musicChords are the pad chords in MIDI note numbers, all from D dorian,
// voiced open and led smoothly from each chord to the next (and from the last
// back to the first). Drafted by a local LLM, checked by music_test.go.
var musicChords = [][]int{
	{50, 53, 60, 64}, // Dm9 without fifth
	{53, 57, 60, 64}, // Fmaj7
	{52, 55, 59, 62}, // Em7
	{50, 55, 59, 64}, // G6/9 without root doubling
	{52, 55, 57, 60}, // Am7
	{53, 57, 60, 62}, // F6
	{53, 57, 60, 64}, // Fmaj7
	{50, 53, 57, 60}, // Dm7
}

const (
	padAttack  = 8.0  // s
	padRelease = 10.0 // s
	padGain    = 0.08 // per pad voice
	droneGain  = 0.1
	bellGain   = 0.08
	bellDecay  = 2.5  // s, time constant
	bellLife   = 12.0 // s, then the voice is dropped
	echoFB     = 0.45 // echo feedback
	echoWet    = 0.5  // echo level in the output
)

// midiFreq returns the frequency of MIDI note n, A4 (69) at 440 Hz.
func midiFreq(n int) float64 { // Hz
	return 440 * math.Pow(2, float64(n-69)/12)
}

// smooth is a smoothstep from 0 at x <= 0 to 1 at x >= 1.
func smooth(x float64) float64 {
	x = min(max(x, 0), 1)
	return x * x * (3 - 2*x)
}

// musicVoice is one sounding note.
type musicVoice struct {
	freq   float64    // Hz
	gain   float64    // peak amplitude
	pan    float64    // -1 left to 1 right
	bell   bool       // a decaying bell; otherwise a pad with attack and release
	start  int64      // sample the note began
	end    int64      // sample the pad's release began, or -1 while held
	lfo    float64    // Hz, slow swell of a pad
	phases [3]float64 // rad, oscillator phases
}

// env returns the voice's amplitude at sample t and whether it has ended.
func (v *musicVoice) env(t int64) (float64, bool) {
	age := float64(t-v.start) / musicRate // s
	if v.bell {
		if age > bellLife {
			return 0, true
		}
		return math.Exp(-age/bellDecay) * smooth(age/0.01), false
	}
	a := smooth(age / padAttack)
	if v.end >= 0 {
		rel := float64(t-v.end) / musicRate // s
		if rel > padRelease {
			return 0, true
		}
		a *= 1 - smooth(rel/padRelease)
	}
	return a * (0.75 + 0.25*math.Sin(2*math.Pi*v.lfo*age)), false
}

// sample returns the voice's next mono sample and advances its phases.
func (v *musicVoice) sample() float64 {
	step := 2 * math.Pi * v.freq / musicRate
	var s float64
	if v.bell {
		// A sine with a quiet inharmonic partial, like a small bell.
		s = math.Sin(v.phases[0]) + 0.2*math.Sin(v.phases[1])
		v.phases[0] += step
		v.phases[1] += step * 2.76
	} else {
		// Two slightly detuned sines and a soft octave: a slow beating pad.
		s = 0.5*math.Sin(v.phases[0]) + 0.5*math.Sin(v.phases[1]) + 0.12*math.Sin(v.phases[2])
		v.phases[0] += step * 0.999
		v.phases[1] += step * 1.001
		v.phases[2] += step * 2
	}
	for i := range v.phases {
		v.phases[i] = math.Mod(v.phases[i], 2*math.Pi)
	}
	return s
}

// musicSynth generates the music as 32-bit float little-endian stereo PCM.
// It is an endless io.Reader for audio.Context.NewPlayerF32.
type musicSynth struct {
	rng       *rand.Rand
	t         int64 // samples generated
	chord     int   // index into musicChords
	nextChord int64 // sample of the next chord change
	nextBell  int64 // sample of the next bell
	voices    []musicVoice
	echoL     []float64 // echo delay lines
	echoR     []float64
	echoPos   int
}

func newMusicSynth(seed uint64) *musicSynth {
	return &musicSynth{
		rng:      rand.New(rand.NewPCG(seed, 0x6d75736963)),
		chord:    -1,
		nextBell: 6 * musicRate,
		echoL:    make([]float64, musicRate*45/100), // 0.45 s
		echoR:    make([]float64, musicRate*60/100), // 0.6 s
	}
}

// changeChord releases the held pads and starts the next chord.
func (m *musicSynth) changeChord() {
	for i := range m.voices {
		if !m.voices[i].bell && m.voices[i].end < 0 {
			m.voices[i].end = m.t
		}
	}
	m.chord = (m.chord + 1) % len(musicChords)
	c := musicChords[m.chord]
	for i, n := range c {
		m.voices = append(m.voices, musicVoice{freq: midiFreq(n), gain: padGain, pan: -0.6 + 1.2*float64(i)/float64(len(c)-1),
			start: m.t, end: -1, lfo: 0.03 + 0.07*m.rng.Float64()})
	}
	m.voices = append(m.voices, musicVoice{freq: midiFreq(c[0] - 12), gain: droneGain, start: m.t, end: -1, lfo: 0.02})
	m.nextChord = m.t + int64((20+10*m.rng.Float64())*musicRate)
}

// ringBell starts a bell on a tone of the current chord, one or two octaves up.
func (m *musicSynth) ringBell() {
	c := musicChords[m.chord]
	n := c[m.rng.IntN(len(c))] + 12*(1+m.rng.IntN(2))
	m.voices = append(m.voices, musicVoice{freq: midiFreq(n), gain: bellGain, pan: 1.6*m.rng.Float64() - 0.8, bell: true, start: m.t})
	m.nextBell = m.t + int64((4+10*m.rng.Float64())*musicRate)
}

// next returns the next stereo frame.
func (m *musicSynth) next() (l, r float64) {
	if m.t >= m.nextChord {
		m.changeChord()
	}
	if m.t >= m.nextBell {
		m.ringBell()
	}
	var sendL, sendR float64
	live := m.voices[:0]
	for _, v := range m.voices {
		a, done := v.env(m.t)
		if done {
			continue
		}
		s := v.gain * a * v.sample()
		gl, gr := math.Sqrt((1-v.pan)/2), math.Sqrt((1+v.pan)/2) // equal-power pan
		l += s * gl
		r += s * gr
		if v.bell {
			sendL += s * gl
			sendR += s * gr
		}
		live = append(live, v)
	}
	m.voices = live
	// Ping-pong echo on the bells: each side feeds the other.
	el, er := m.echoL[m.echoPos%len(m.echoL)], m.echoR[m.echoPos%len(m.echoR)]
	m.echoL[m.echoPos%len(m.echoL)] = sendL + echoFB*er
	m.echoR[m.echoPos%len(m.echoR)] = sendR + echoFB*el
	m.echoPos++
	m.t++
	return math.Tanh(l + echoWet*el), math.Tanh(r + echoWet*er)
}

// Read fills p with whole frames (8 bytes each) and never ends.
func (m *musicSynth) Read(p []byte) (int, error) {
	n := len(p) / 8 * 8
	for i := 0; i < n; i += 8 {
		l, r := m.next()
		binary.LittleEndian.PutUint32(p[i:], math.Float32bits(float32(l)))
		binary.LittleEndian.PutUint32(p[i+4:], math.Float32bits(float32(r)))
	}
	return n, nil
}
