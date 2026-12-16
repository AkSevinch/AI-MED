package docparse

import (
	"archive/zip"
	"bytes"
	"testing"
)

func TestDetectBytes(t *testing.T) {
	docx := newDocx(t, "<w:document xmlns:w=\"x\"><w:body/></w:document>")
	tests := []struct {
		name     string
		filename string
		data     []byte
		want     bool
	}{
		{"pdf", "analysis.pdf", []byte("%PDF-1.7\n"), true},
		{"png", "analysis.png", []byte{0x89, 'P', 'N', 'G', 0x0d, 0x0a, 0x1a, 0x0a}, true},
		{"jpeg", "analysis.jpg", []byte{0xff, 0xd8, 0xff, 0xe0}, true},
		{"docx", "analysis.docx", docx, true},
		{"extension mismatch", "analysis.pdf", []byte("not a PDF"), false},
		{"bad docx", "analysis.docx", []byte("not a zip"), false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			_, ok := DetectBytes(tc.filename, tc.data)
			if ok != tc.want {
				t.Fatalf("DetectBytes(%q) ok=%v, want %v", tc.filename, ok, tc.want)
			}
		})
	}
}

func newDocx(t *testing.T, xml string) []byte {
	t.Helper()
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	w, err := zw.Create("word/document.xml")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := w.Write([]byte(xml)); err != nil {
		t.Fatal(err)
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}
