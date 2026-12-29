// Package buecherfake lays audiobooks into a folder, for the tests and the
// demo: MP3s that say how long they play and hold almost nothing.
package buecherfake

import (
	"encoding/binary"
	"os"
	"path/filepath"
)

// MP3 is a file of sekunden: a first frame that counts them, a second one,
// and voll after them.
func MP3(sekunden float64, voll string) []byte {
	rahmen := make([]byte, 417) // MPEG 1 layer III, 128 kbit/s, 44.1 kHz
	copy(rahmen, []byte{0xFF, 0xFB, 0x90, 0x00})
	erster := append([]byte{}, rahmen...)
	copy(erster[36:], "Xing\x00\x00\x00\x01")
	binary.BigEndian.PutUint32(erster[44:], uint32(sekunden*44100/1152+0.5))
	return append(append(erster, rahmen...), voll...)
}

// Lege puts a file into the shelf's folder.
func Lege(regal, name string, inhalt []byte) error {
	p := filepath.Join(regal, filepath.FromSlash(name))
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		return err
	}
	return os.WriteFile(p, inhalt, 0o644)
}
