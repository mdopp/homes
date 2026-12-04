package ha

import "encoding/binary"

// STT is the box's speech-to-text through Home Assistant (haus#63): its
// provider (HOMES_STT_PROVIDER, e.g. stt.faster_whisper) and the language
// as that provider names it (HOMES_STT_LANGUAGE, default de). Whisper on
// the box hears it; nothing leaves the house.
type STT struct {
	Provider, Language string
}

// Hoert says whether c can hear with s: an HA and a provider's name.
func (s STT) Hoert(c *Client) bool {
	return c != nil && s.Provider != "" && STTProviderRE.MatchString(s.Provider)
}

// Sprache is the language to transcribe in, de when none is set.
func (s STT) Sprache() string {
	if s.Language == "" {
		return "de"
	}
	return s.Language
}

// WAVRate reads a WAV's header: 16-bit mono PCM with some sound, at a rate
// speech-to-text takes (8–48 kHz). Anything else is no recording Homes
// passes on.
func WAVRate(b []byte) (int, bool) {
	if len(b) < 44 || string(b[0:4]) != "RIFF" || string(b[8:12]) != "WAVE" {
		return 0, false
	}
	rate, pcm := 0, false
	for off := 12; off+8 <= len(b); {
		id, size := string(b[off:off+4]), int(binary.LittleEndian.Uint32(b[off+4:off+8]))
		body := off + 8
		switch id {
		case "fmt ":
			if size < 16 || body+size > len(b) {
				return 0, false
			}
			format, channels := binary.LittleEndian.Uint16(b[body:]), binary.LittleEndian.Uint16(b[body+2:])
			rate = int(binary.LittleEndian.Uint32(b[body+4:]))
			bits := binary.LittleEndian.Uint16(b[body+14:])
			pcm = format == 1 && channels == 1 && bits == 16 && rate >= 8000 && rate <= 48000
		case "data":
			return rate, pcm && size > 0 && body+size <= len(b)
		}
		if size < 0 || size > len(b) {
			return 0, false
		}
		off = body + size + size%2
	}
	return 0, false
}
