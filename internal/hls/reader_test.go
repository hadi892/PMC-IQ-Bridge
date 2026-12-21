package hls

import (
	"errors"
	"testing"
)

func TestParseMediaPlaylist(t *testing.T) {
	input := []byte("#EXTM3U\n#EXT-X-TARGETDURATION:6\n#EXT-X-MEDIA-SEQUENCE:42\n#EXTINF:6.0,\nseg42.ts\n#EXTINF:6.0,\nseg43.ts\n#EXT-X-ENDLIST\n")
	_, playlist, err := parsePlaylist(input)
	if err != nil {
		t.Fatal(err)
	}
	if playlist.mediaSequence != 42 || len(playlist.segments) != 2 || !playlist.endList {
		t.Fatalf("unexpected parsed playlist: %+v", playlist)
	}
}

func TestParseMasterPlaylist(t *testing.T) {
	input := []byte("#EXTM3U\n#EXT-X-STREAM-INF:BANDWIDTH=900000,RESOLUTION=640x360\nlow/index.m3u8\n#EXT-X-STREAM-INF:BANDWIDTH=2400000,RESOLUTION=1280x720\nhigh/index.m3u8\n")
	variants, _, err := parsePlaylist(input)
	if err != nil {
		t.Fatal(err)
	}
	selected, err := selectVariant(variants, 1000000)
	if err != nil {
		t.Fatal(err)
	}
	if selected.uri != "low/index.m3u8" {
		t.Fatalf("selected %q, want low variant", selected.uri)
	}
}

func TestRejectEncryptedPlaylist(t *testing.T) {
	input := []byte("#EXTM3U\n#EXT-X-KEY:METHOD=AES-128,URI=\"key.bin\"\n#EXTINF:6,\nseg.ts\n")
	_, _, err := parsePlaylist(input)
	if !errors.Is(err, ErrUnsupportedPlaylist) {
		t.Fatalf("got %v, want ErrUnsupportedPlaylist", err)
	}
}
