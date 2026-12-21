// Package hls provides a small, dependency-free HLS MPEG-TS reader.
package hls

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

var (
	ErrUnsupportedPlaylist = errors.New("hls: unsupported playlist feature")
	ErrNoSegments           = errors.New("hls: playlist contains no media segments")
)

type segment struct {
	uri string
}

type mediaPlaylist struct {
	segments      []segment
	mediaSequence uint64
	targetDuration time.Duration
	endList       bool
}

type variant struct {
	uri       string
	bandwidth int64
}

// Reader fetches MPEG-TS media segments from an HLS media playlist.
// It follows one master-playlist variant and refreshes live playlists.
// Encrypted segments and fragmented-MP4 playlists are rejected explicitly.
type Reader struct {
	ctx          context.Context
	client       *http.Client
	playlistURL  *url.URL
	playlist     mediaPlaylist
	segmentIndex int
	nextSequence uint64
	current      []byte
	offset       int
	ended        bool
}

// Open loads an HLS playlist. If maxBandwidth is positive, it selects the
// highest variant not exceeding that limit; otherwise it selects the lowest
// advertised bandwidth to reduce data use.
func Open(ctx context.Context, playlistURL string, client *http.Client, maxBandwidth int64) (*Reader, error) {
	if ctx == nil {
		ctx = context.Background()
	}
	if client == nil {
		client = &http.Client{Timeout: 30 * time.Second}
	}
	parsedURL, err := url.Parse(playlistURL)
	if err != nil || (parsedURL.Scheme != "http" && parsedURL.Scheme != "https") || parsedURL.Host == "" {
		return nil, fmt.Errorf("hls: invalid HTTP(S) playlist URL")
	}

	body, finalURL, err := fetch(ctx, client, parsedURL)
	if err != nil {
		return nil, err
	}
	variants, media, err := parsePlaylist(body)
	if err != nil {
		return nil, err
	}
	if len(variants) > 0 {
		selected, err := selectVariant(variants, maxBandwidth)
		if err != nil {
			return nil, err
		}
		parsedURL, err = finalURL.Parse(selected.uri)
		if err != nil {
			return nil, err
		}
		body, finalURL, err = fetch(ctx, client, parsedURL)
		if err != nil {
			return nil, err
		}
		_, media, err = parsePlaylist(body)
		if err != nil {
			return nil, err
		}
	}
	if len(media.segments) == 0 && !media.endList {
		return nil, ErrNoSegments
	}
	return &Reader{
		ctx: ctx, client: client, playlistURL: finalURL, playlist: media,
		nextSequence: media.mediaSequence,
	}, nil
}

// Read implements io.Reader and yields concatenated media-segment bytes.
func (r *Reader) Read(p []byte) (int, error) {
	if len(p) == 0 {
		return 0, nil
	}
	for {
		if r.offset < len(r.current) {
			n := copy(p, r.current[r.offset:])
			r.offset += n
			return n, nil
		}
		if r.ended {
			return 0, io.EOF
		}
		if err := r.loadNextSegment(); err != nil {
			return 0, err
		}
	}
}

func (r *Reader) loadNextSegment() error {
	for {
		for r.segmentIndex < len(r.playlist.segments) {
			seq := r.playlist.mediaSequence + uint64(r.segmentIndex)
			seg := r.playlist.segments[r.segmentIndex]
			r.segmentIndex++
			if seq < r.nextSequence {
				continue
			}
			segmentURL, err := r.playlistURL.Parse(seg.uri)
			if err != nil {
				return err
			}
			data, _, err := fetch(r.ctx, r.client, segmentURL)
			if err != nil {
				return err
			}
			r.nextSequence = seq + 1
			r.current, r.offset = data, 0
			return nil
		}

		if r.playlist.endList {
			r.ended = true
			return nil
		}

		wait := r.playlist.targetDuration / 2
		if wait < 500*time.Millisecond {
			wait = 500 * time.Millisecond
		}
		timer := time.NewTimer(wait)
		select {
		case <-r.ctx.Done():
			timer.Stop()
			return r.ctx.Err()
		case <-timer.C:
		}

		body, finalURL, err := fetch(r.ctx, r.client, r.playlistURL)
		if err != nil {
			return err
		}
		_, updated, err := parsePlaylist(body)
		if err != nil {
			return err
		}
		r.playlistURL = finalURL
		r.playlist = updated
		r.segmentIndex = 0
		if len(updated.segments) > 0 && updated.mediaSequence > r.nextSequence {
			// The live window advanced beyond our next unread segment.
			r.nextSequence = updated.mediaSequence
		}
	}
}

func fetch(ctx context.Context, client *http.Client, target *url.URL) ([]byte, *url.URL, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, target.String(), nil)
	if err != nil {
		return nil, nil, err
	}
	req.Header.Set("User-Agent", "PMC-IQ-Bridge/1.0")
	req.Header.Set("Accept", "application/vnd.apple.mpegurl,video/mp2t,*/*")
	resp, err := client.Do(req)
	if err != nil {
		return nil, nil, fmt.Errorf("hls: GET %s: %w", target.Redacted(), err)
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, nil, fmt.Errorf("hls: GET %s: HTTP %s", target.Redacted(), resp.Status)
	}
	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, nil, err
	}
	finalURL := target
	if resp.Request != nil && resp.Request.URL != nil {
		finalURL = resp.Request.URL
	}
	return data, finalURL, nil
}

func parsePlaylist(data []byte) ([]variant, mediaPlaylist, error) {
	var variants []variant
	var media mediaPlaylist
	scanner := bufio.NewScanner(strings.NewReader(string(data)))
	scanner.Buffer(make([]byte, 4096), 1024*1024)
	var pendingBandwidth int64
	var pendingDuration bool

	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}
		if !strings.HasPrefix(line, "#") {
			if pendingDuration {
				media.segments = append(media.segments, segment{uri: line})
				pendingDuration = false
			} else if pendingBandwidth > 0 {
				variants = append(variants, variant{uri: line, bandwidth: pendingBandwidth})
				pendingBandwidth = 0
			}
			continue
		}

		switch {
		case strings.HasPrefix(line, "#EXT-X-STREAM-INF:"):
			if strings.Contains(line, "AUDIO=") {
				return nil, media, ErrUnsupportedPlaylist
			}
			value := attribute(line, "BANDWIDTH")
			bandwidth, err := strconv.ParseInt(value, 10, 64)
			if err != nil || bandwidth <= 0 {
				return nil, media, fmt.Errorf("hls: invalid variant bandwidth")
			}
			pendingBandwidth = bandwidth
		case strings.HasPrefix(line, "#EXTINF:"):
			pendingDuration = true
		case strings.HasPrefix(line, "#EXT-X-MEDIA-SEQUENCE:"):
			n, err := strconv.ParseUint(strings.TrimPrefix(line, "#EXT-X-MEDIA-SEQUENCE:"), 10, 64)
			if err != nil {
				return nil, media, fmt.Errorf("hls: invalid media sequence")
			}
			media.mediaSequence = n
		case strings.HasPrefix(line, "#EXT-X-TARGETDURATION:"):
			seconds, err := strconv.Atoi(strings.TrimPrefix(line, "#EXT-X-TARGETDURATION:"))
			if err == nil && seconds > 0 {
				media.targetDuration = time.Duration(seconds) * time.Second
			}
		case line == "#EXT-X-ENDLIST":
			media.endList = true
		case strings.HasPrefix(line, "#EXT-X-KEY:"):
			if !strings.Contains(line, "METHOD=NONE") {
				return nil, media, ErrUnsupportedPlaylist
			}
		case strings.HasPrefix(line, "#EXT-X-MEDIA:"):
			if strings.Contains(line, "TYPE=AUDIO") && strings.Contains(line, "URI=") {
				return nil, media, ErrUnsupportedPlaylist
			}
		case strings.HasPrefix(line, "#EXT-X-MAP:"),
			strings.HasPrefix(line, "#EXT-X-BYTERANGE:"),
			strings.HasPrefix(line, "#EXT-X-PART:"):
			return nil, media, ErrUnsupportedPlaylist
		}
	}
	if err := scanner.Err(); err != nil {
		return nil, media, err
	}
	return variants, media, nil
}

func attribute(line, name string) string {
	needle := name + "="
	for _, field := range strings.Split(strings.TrimPrefix(line, "#EXT-X-STREAM-INF:"), ",") {
		field = strings.TrimSpace(field)
		if strings.HasPrefix(field, needle) {
			return strings.Trim(field[len(needle):], "\"")
		}
	}
	return ""
}

func selectVariant(variants []variant, maxBandwidth int64) (variant, error) {
	if len(variants) == 0 {
		return variant{}, ErrNoSegments
	}
	selected := variants[0]
	if maxBandwidth <= 0 {
		for _, candidate := range variants[1:] {
			if candidate.bandwidth < selected.bandwidth {
				selected = candidate
			}
		}
		return selected, nil
	}
	found := false
	for _, candidate := range variants {
		if candidate.bandwidth <= maxBandwidth && (!found || candidate.bandwidth > selected.bandwidth) {
			selected, found = candidate, true
		}
	}
	if !found {
		return variant{}, fmt.Errorf("hls: no variant at or below %d bit/s", maxBandwidth)
	}
	return selected, nil
}
