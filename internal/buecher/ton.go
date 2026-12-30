package buecher

import (
	"bytes"
	"encoding/binary"
	"io"
	"strconv"
	"strings"
	"unicode/utf16"
)

// What an audio file says of itself: an MP3's ID3v2 tag and frames, an MP4's
// length. Read here so the box needs no program and no library for it; the
// order of a book's files follows the same two numbers Music Assistant takes
// (filesystem_local), so a place in a book is the same on both.

// tonInfo is one file's: seconds, its place, its words, where its picture lies.
type tonInfo struct {
	Dauer              float64
	CD, Stueck         int
	Titel, Album, Von  string
	bildAb, bildLaenge int64
}

const (
	hoechstTag  = 32 << 20 // an ID3 tag longer than that is none
	hoechstText = 8 << 10
	probe       = 60 // frames of one bit rate that make a constant one
)

// liesTon reads r, size bytes long, as the kind its name ends in.
func liesTon(r io.ReaderAt, size int64, endung string) tonInfo {
	if endung == ".mp3" {
		return liesMP3(r, size)
	}
	return tonInfo{Dauer: mp4Dauer(r, 0, size, 0)}
}

func liesMP3(r io.ReaderAt, size int64) (t tonInfo) {
	kopf := make([]byte, 10)
	ab := int64(0)
	if n, _ := r.ReadAt(kopf, 0); n == 10 && string(kopf[:3]) == "ID3" {
		laenge := int64(ID3Zahl(kopf[6:10]))
		if laenge <= hoechstTag && kopf[3] >= 3 && kopf[3] <= 4 {
			t.id3(r, 10, 10+laenge, kopf[3])
		}
		ab = 10 + laenge
	}
	t.Dauer = mp3Dauer(r, ab, size)
	return t
}

// ID3Zahl is an ID3 number: seven bits a byte.
func ID3Zahl(b []byte) int { return int(b[0])<<21 | int(b[1])<<14 | int(b[2])<<7 | int(b[3]) }

// id3 reads the frames of an ID3v2.3 or 2.4 tag between ab and bis.
func (t *tonInfo) id3(r io.ReaderAt, ab, bis int64, version byte) {
	kopf := make([]byte, 10)
	for ab+10 < bis {
		if n, _ := r.ReadAt(kopf, ab); n < 10 || kopf[0] == 0 {
			return
		}
		laenge := int64(binary.BigEndian.Uint32(kopf[4:8]))
		if version == 4 {
			laenge = int64(ID3Zahl(kopf[4:8]))
		}
		ab += 10
		if laenge <= 0 || ab+laenge > bis {
			return
		}
		switch id := string(kopf[:4]); id {
		case "TIT2", "TALB", "TPE1", "TRCK", "TPOS":
			b := make([]byte, min(laenge, hoechstText))
			n, _ := r.ReadAt(b, ab)
			s := ID3Text(b[:n])
			switch id {
			case "TIT2":
				t.Titel = s
			case "TALB":
				t.Album = s
			case "TPE1":
				t.Von = s
			case "TRCK":
				t.Stueck = nummer(s)
			case "TPOS":
				t.CD = nummer(s)
			}
		case "APIC":
			if t.bildLaenge == 0 && kopf[9] == 0 { // neither packed nor encrypted
				t.bildAb, t.bildLaenge = ab, laenge
			}
		}
		ab += laenge
	}
}

// nummer is the 3 of "3/12"; 0 for none.
func nummer(s string) int {
	s, _, _ = strings.Cut(s, "/")
	n, _ := strconv.Atoi(strings.TrimSpace(s))
	return max(n, 0)
}

// ID3Text is a text frame's first text in its encoding.
func ID3Text(b []byte) string {
	if len(b) < 2 {
		return ""
	}
	art, b := b[0], b[1:]
	var s string
	switch art {
	case 1, 2: // UTF-16, with or without its mark
		var o binary.ByteOrder = binary.BigEndian
		if len(b) >= 2 && b[0] == 0xFF && b[1] == 0xFE {
			o = binary.LittleEndian
		}
		u := make([]uint16, len(b)/2)
		for i := range u {
			u[i] = o.Uint16(b[2*i:])
		}
		s = strings.TrimPrefix(string(utf16.Decode(u)), "\uFEFF")
	case 3:
		s = strings.ToValidUTF8(string(b), "")
	default: // Latin-1
		rs := make([]rune, len(b))
		for i, c := range b {
			rs[i] = rune(c)
		}
		s = string(rs)
	}
	s, _, _ = strings.Cut(s, "\x00")
	return strings.TrimSpace(s)
}

// bildAus is the picture in an APIC frame: its encoding, MIME type, kind and
// a description come first.
func bildAus(b []byte) []byte {
	for _, anfang := range [][]byte{{0xFF, 0xD8, 0xFF}, {0x89, 'P', 'N', 'G'}} {
		if i := bytes.Index(b[:min(len(b), 1024)], anfang); i >= 0 {
			return b[i:]
		}
	}
	return nil
}

var (
	bitraten = [2][16]int{ // kbit/s of layer III: MPEG 1, MPEG 2 and 2.5
		{0, 32, 40, 48, 56, 64, 80, 96, 112, 128, 160, 192, 224, 256, 320, 0},
		{0, 8, 16, 24, 32, 40, 48, 56, 64, 80, 96, 112, 128, 144, 160, 0},
	}
	abtastung = [4]int{44100, 48000, 32000, 0}
)

// rahmen is one MP3 frame's header: its bytes, its samples a second and in it.
type rahmen struct{ laenge, bitrate, rate, werte, xing int }

func liesRahmen(b []byte) (f rahmen, ok bool) {
	if len(b) < 4 || b[0] != 0xFF || b[1]&0xE6 != 0xE2 { // sync, layer III
		return f, false
	}
	version, mono := b[1]>>3&3, b[3]>>6 == 3 // 3: MPEG 1, 2: MPEG 2, 0: MPEG 2.5
	if version == 1 {
		return f, false
	}
	zwei := 0
	f.werte, f.xing = 1152, 36
	if version != 3 {
		zwei, f.werte, f.xing = 1, 576, 21
	}
	if mono {
		f.xing = map[int]int{0: 21, 1: 13}[zwei]
	}
	f.bitrate = bitraten[zwei][b[2]>>4] * 1000
	f.rate = abtastung[b[2]>>2&3] >> map[byte]int{3: 0, 2: 1, 0: 2}[version]
	if f.bitrate == 0 || f.rate == 0 {
		return f, false
	}
	f.laenge = f.werte/8*f.bitrate/f.rate + int(b[2]>>1&1)
	return f, true
}

// mp3Dauer is how long the frames from ab on play: as the first one counts
// them (Xing, Info), else by the bit rate, else, when that changes, by
// walking through them all.
func mp3Dauer(r io.ReaderAt, ab, size int64) float64 {
	b := make([]byte, 64<<10)
	n, _ := r.ReadAt(b, ab)
	b = b[:n]
	i, f, ok := 0, rahmen{}, false
	for ; i+4 <= len(b); i++ { // the first frame another one follows
		if f, ok = liesRahmen(b[i:]); ok {
			if i+f.laenge+4 > len(b) {
				break
			}
			if _, ok = liesRahmen(b[i+f.laenge:]); ok {
				break
			}
		}
	}
	if !ok {
		return 0
	}
	if x := i + f.xing; x+12 <= len(b) && (string(b[x:x+4]) == "Xing" || string(b[x:x+4]) == "Info") && b[x+7]&1 != 0 {
		return float64(binary.BigEndian.Uint32(b[x+8:])) * float64(f.werte) / float64(f.rate)
	}
	ab += int64(i)
	kopf, dauer := make([]byte, 4), 0.0
	gleich := true
	for o, k := ab, 0; o+4 <= size; k++ {
		if k == probe && gleich {
			return float64(size-ab) * 8 / float64(f.bitrate)
		}
		if n, _ := r.ReadAt(kopf, o); n < 4 {
			break
		}
		g, ok := liesRahmen(kopf)
		if !ok {
			break // the tag at the end
		}
		gleich = gleich && g.bitrate == f.bitrate
		dauer += float64(g.werte) / float64(g.rate)
		o += int64(g.laenge)
	}
	return dauer
}

// mp4Dauer finds moov/mvhd between ab and bis.
func mp4Dauer(r io.ReaderAt, ab, bis int64, tief int) float64 {
	b := make([]byte, 40)
	for ab+8 <= bis {
		n, _ := r.ReadAt(b, ab)
		if n < 32 {
			return 0
		}
		laenge, kopf := int64(binary.BigEndian.Uint32(b)), int64(8)
		if laenge == 1 {
			laenge, kopf = int64(binary.BigEndian.Uint64(b[8:])), 16
		} else if laenge == 0 {
			laenge = bis - ab
		}
		if laenge < kopf || laenge > bis-ab {
			return 0
		}
		switch string(b[4:8]) {
		case "moov":
			if tief == 0 {
				return mp4Dauer(r, ab+kopf, ab+laenge, 1)
			}
		case "mvhd":
			je, dauer := uint64(binary.BigEndian.Uint32(b[20:])), uint64(binary.BigEndian.Uint32(b[24:]))
			if b[8] == 1 {
				je, dauer = uint64(binary.BigEndian.Uint32(b[28:])), binary.BigEndian.Uint64(b[32:])
			}
			if je == 0 {
				return 0
			}
			return float64(dauer) / float64(je)
		}
		ab += laenge
	}
	return 0
}
