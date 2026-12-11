package calling

import "testing"

func TestDetectSafeAudioType(t *testing.T) {
	cases := []struct {
		name     string
		data     []byte
		wantOK   bool
		wantMime string
		wantExt  string
	}{
		{"valid_webm", append([]byte{0x1A, 0x45, 0xDF, 0xA3}, make([]byte, 20)...), true, "audio/webm", ".webm"},
		{"valid_ogg", append([]byte("OggS"), make([]byte, 20)...), true, "audio/ogg", ".ogg"},
		{"valid_mp4", append([]byte{0x00, 0x00, 0x00, 0x18, 'f', 't', 'y', 'p'}, make([]byte, 16)...), true, "audio/mp4", ".m4a"},
		{"valid_wav", append([]byte("RIFF\x00\x00\x00\x00WAVE"), make([]byte, 16)...), true, "audio/wav", ".wav"},
		{"reject_html", []byte("<html><script>alert(1)</script></html>"), false, "", ""},
		{"reject_svg", []byte("<svg xmlns='http://www.w3.org/2000/svg'></svg>"), false, "", ""},
		{"reject_short", []byte("short"), false, "", ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			mime, ext, ok := detectSafeAudioType(tc.data)
			if ok != tc.wantOK || mime != tc.wantMime || ext != tc.wantExt {
				t.Fatalf("got (%q, %q, %v), want (%q, %q, %v)", mime, ext, ok, tc.wantMime, tc.wantExt, tc.wantOK)
			}
		})
	}
}
