// Package homes holds what Homes gives to another program to run:
// custom_components/homes, its extension of Home Assistant.
package homes

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"embed"
	"io/fs"
	"strings"
)

//go:embed all:custom_components/homes
var integration embed.FS

// Integration is the extension as a tar.gz, the same bytes for the same Homes.
func Integration() ([]byte, error) {
	var b bytes.Buffer
	z := gzip.NewWriter(&b)
	t := tar.NewWriter(z)
	err := fs.WalkDir(integration, "custom_components/homes", func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || strings.HasSuffix(p, ".pyc") {
			return err
		}
		c, err := integration.ReadFile(p)
		if err == nil {
			err = t.WriteHeader(&tar.Header{Name: p, Mode: 0o644, Size: int64(len(c)), Typeflag: tar.TypeReg})
		}
		if err == nil {
			_, err = t.Write(c)
		}
		return err
	})
	if err == nil {
		err = t.Close()
	}
	if err == nil {
		err = z.Close()
	}
	return b.Bytes(), err
}
