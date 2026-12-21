package qq

import "testing"

func TestSniffExtRecognizesMediaContainers(t *testing.T) {
	cases := []struct {
		data []byte
		want string
	}{
		{[]byte("\x89PNG\r\n\x1a\n"), ".png"},
		{[]byte("GIF89a"), ".gif"},
		{[]byte("RIFF\x00\x00\x00\x00WEBPVP8 "), ".webp"},
		{[]byte("RIFF\x00\x00\x00\x00WAVEfmt "), ".wav"},
		{[]byte("\x00\x00\x00\x18ftypmp42"), ".mp4"},
		{[]byte("\x1a\x45\xdf\xa3"), ".webm"},
		{[]byte("OggS\x00\x02"), ".ogg"},
		{[]byte("fLaC\x00\x00"), ".flac"},
		{[]byte("ID3\x04\x00"), ".mp3"},
		{[]byte("\x02#!SILK_V3"), ".silk"},
		{[]byte{0xff, 0xd8, 0xff, 0xe0}, ".jpg"},
	}
	for _, c := range cases {
		if got := sniffExt(c.data); got != c.want {
			t.Fatalf("sniffExt(%q) = %q, want %q", c.data, got, c.want)
		}
	}
}
