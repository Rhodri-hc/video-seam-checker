package main

import (
	"bytes"
	"encoding/json"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func TestDemo(t *testing.T) {
	if _, e := exec.LookPath("ffmpeg"); e != nil {
		t.Skip("requires FFmpeg")
	}
	var out bytes.Buffer
	dest := filepath.Join(t.TempDir(), "contact.png")
	if e := run([]string{"--demo", "--json", "--strip", dest}, &out); e != nil {
		t.Fatal(e)
	}
	var r report
	if e := json.Unmarshal(out.Bytes(), &r); e != nil {
		t.Fatal(e)
	}
	if r.Join != 150 || len(r.Samples) != 6 || r.Samples[0].Frame != 147 || r.Ratio == nil || math.Abs(*r.Ratio-13) > 0.001 {
		t.Fatalf("invalid demo: %v", r)
	}
	png, e := os.ReadFile(dest)
	if e != nil || !bytes.HasPrefix(png, []byte("\x89PNG")) {
		t.Fatal("no contact sheet")
	}
	if run([]string{"--demo", "--strip", dest}, &out) == nil {
		t.Error("should not overwrite PNG")
	}
}
func TestInvalid(t *testing.T) {
	for _, args := range [][]string{{"--demo", "video.mp4"}, {"--frame", "1", "input"}, {"--frame", "95", "missing-file.mp4"}, {"--demo", "--strip", "output.txt"}} {
		var b bytes.Buffer
		if run(args, &b) == nil {
			t.Errorf("expected error: %v", args)
		}
	}
}
func TestStaticAndTruncated(t *testing.T) {
	pair := []byte("frame:0 pts:0 pts_time:0\nlavfi.signalstats.YDIF=0\n")
	r, e := parse(bytes.Repeat(pair, 6), 150)
	if e != nil || r.Ratio != nil {
		t.Fatal("zero baseline")
	}
	if _, e = parse(bytes.Repeat(pair, 5), 150); e == nil {
		t.Fatal("short input")
	}
}
