package wave

import (
	"bytes"
	"encoding/binary"
	"slices"
	"testing"
)

// TestWriteLarge writes more samples than Write converts at once.
func TestWriteLarge(t *testing.T) {
	want := make([]int16, 5000)
	for i := range want {
		want[i] = int16(i)
	}

	var out bytes.Buffer
	w := NewWriter(&out, 44100)
	n, err := w.Write(want)
	if err != nil {
		t.Fatal(err)
	}
	if n != len(want) {
		t.Errorf("Write returned %d, want %d", n, len(want))
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}

	const headerSize = 0x2C
	data := out.Bytes()[headerSize:]
	if len(data) != 2*len(want) {
		t.Fatalf("got %d bytes of samples, want %d", len(data), 2*len(want))
	}
	got := make([]int16, len(want))
	for i := range got {
		got[i] = int16(binary.LittleEndian.Uint16(data[2*i:]))
	}
	if !slices.Equal(got, want) {
		t.Error("samples differ from the ones written")
	}
}
