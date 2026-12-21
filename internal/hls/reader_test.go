package hls

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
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

func TestOpenReadsHTTPMediaSegment(t *testing.T) {
	segment := []byte{0x47, 0x00, 0x10, 0x10, 1, 2, 3, 4}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/index.m3u8":
			w.Header().Set("Content-Type", "application/vnd.apple.mpegurl")
			_, _ = io.WriteString(w, "#EXTM3U\n#EXT-X-TARGETDURATION:4\n#EXTINF:4,\nsegment.ts\n#EXT-X-ENDLIST\n")
		case "/segment.ts":
			_, _ = w.Write(segment)
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	reader, err := Open(context.Background(), server.URL+"/index.m3u8", server.Client(), 0)
	if err != nil {
		t.Fatal(err)
	}
	got, err := io.ReadAll(reader)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != string(segment) {
		t.Fatalf("got %v, want %v", got, segment)
	}
}
