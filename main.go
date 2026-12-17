package main

import (
	"bufio"
	"bytes"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
)

const demoSource = "nullsrc=s=640x180:r=30:d=8,geq=lum='16+219*between(Y,60,119)*between(X-2*N-24*gte(N,150),20,67)':cb=128:cr=128"

type sample struct {
	Frame      int     `json:"frame"`
	PTS        string  `json:"pts_seconds"`
	Difference float64 `json:"ydif"`
}
type report struct {
	Join    int      `json:"join_frame"`
	Median  float64  `json:"neighbor_median"`
	Ratio   *float64 `json:"join_to_median"`
	Samples []sample `json:"samples"`
}

func parse(raw []byte, join int) (report, error) {
	r := report{Join: join}
	scan := bufio.NewScanner(bytes.NewReader(raw))
	stamp := ""
	const key = "lavfi.signalstats.YDIF="
	for scan.Scan() {
		line := strings.TrimSpace(scan.Text())
		for _, f := range strings.Fields(line) {
			if strings.HasPrefix(f, "pts_time:") {
				stamp = strings.TrimPrefix(f, "pts_time:")
			}
		}
		if !strings.HasPrefix(line, key) {
			continue
		}
		val, err := strconv.ParseFloat(strings.TrimPrefix(line, key), 64)
		if err != nil || math.IsInf(val, 0) || math.IsNaN(val) || val < 0 || stamp == "" {
			return r, errors.New("invalid FFmpeg metadata")
		}
		r.Samples = append(r.Samples, sample{join - 3 + len(r.Samples), stamp, val})
		stamp = ""
	}
	if err := scan.Err(); err != nil {
		return r, err
	}
	if len(r.Samples) != 6 {
		return r, fmt.Errorf("expected six frames, got %d. Choose a join with at least three frames on each side", len(r.Samples))
	}
	var neighbors []float64
	for _, s := range r.Samples {
		if s.Frame != join {
			neighbors = append(neighbors, s.Difference)
		}
	}
	sort.Float64s(neighbors)
	r.Median = neighbors[2]
	if r.Median > 0 {
		x := r.Samples[3].Difference / r.Median
		r.Ratio = &x
	}
	return r, nil
}

func video(input []string, filter string, out ...string) ([]byte, error) {
	args := append([]string{"-hide_banner", "-nostdin", "-loglevel", "error", "-n", "-filter_threads", "1"}, input...)
	args = append(args, "-map", "0:V:0", "-an", "-sn", "-dn", "-vf", filter)
	cmd := exec.Command("ffmpeg", append(args, out...)...)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	raw, e := cmd.Output()
	if e != nil {
		return nil, fmt.Errorf("ffmpeg: %v %s", e, strings.TrimSpace(stderr.String()))
	}
	return raw, nil
}

func run(args []string, w io.Writer) error {
	flags := flag.NewFlagSet("video-seam-checker", flag.ContinueOnError)
	flags.SetOutput(w)
	join := flags.Int("frame", -1, "zero-based index of the first frame after the join (minimum 4)")
	demo := flags.Bool("demo", false, "use a generated 30 fps test pattern with a jump at frame 150")
	js := flags.Bool("json", false, "print the report as JSON")
	strip := flags.String("strip", "", "write a new PNG contact sheet, three frames per row")
	flags.Usage = func() {
		fmt.Fprintln(w, "Video Seam Checker 1.0.0\n  video-seam-checker --demo\n  video-seam-checker --frame 150 [--json] [--strip seam.png] clip.mp4")
		flags.PrintDefaults()
	}
	if len(args) == 0 {
		flags.Usage()
		return nil
	}
	if err := flags.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return nil
		}
		return err
	}
	var in []string
	if *demo {
		if flags.NArg() != 0 || *join != -1 {
			return errors.New("--demo uses its own input and join frame")
		}
		*join = 150
		in = []string{"-f", "lavfi", "-i", demoSource}
	} else {
		if flags.NArg() != 1 || *join < 4 || *join > 2147483644 {
			return errors.New("pass --frame N before one local video path, where N >= 4")
		}
		path, e := filepath.Abs(flags.Arg(0))
		if e != nil {
			return e
		}
		st, e := os.Stat(path)
		if e != nil {
			return e
		}
		if !st.Mode().IsRegular() {
			return errors.New("a regular video file is required")
		}
		in = []string{"-protocol_whitelist", "file", "-i", path}
	}
	var png string
	if *strip != "" {
		if !strings.EqualFold(filepath.Ext(*strip), ".png") {
			return errors.New("--strip needs a .png path")
		}
		var e error
		png, e = filepath.Abs(*strip)
		if e != nil {
			return e
		}
		if _, e = os.Lstat(png); !os.IsNotExist(e) {
			return errors.New("choose a new PNG filename")
		}
	}
	// Keep one extra frame for the first YDIF measurement. Original timestamps are retained.
	span := fmt.Sprintf("trim=start_frame=%d:end_frame=%d", *join-4, *join+3)
	raw, err := video(in, span+",signalstats,trim=start_frame=1,metadata=mode=print:key=lavfi.signalstats.YDIF:file=-", "-f", "null", "-")
	if err != nil {
		return err
	}
	r, err := parse(raw, *join)
	if err != nil {
		return err
	}
	if png != "" {
		filter := fmt.Sprintf("trim=start_frame=%d:end_frame=%d,scale=360:-2,tile=3x2:padding=4:color=gray", *join-3, *join+3)
		if _, err = video(in, filter, "-frames:v", "1", "-c:v", "png", "-f", "image2", "-update", "1", png); err != nil {
			return err
		}
	}
	if *js {
		return json.NewEncoder(w).Encode(r)
	}
	fmt.Fprintln(w, "Frame     PTS (s)       YDIF")
	for _, s := range r.Samples {
		suffix := ""
		if s.Frame == r.Join {
			suffix = "  <-- join"
		}
		fmt.Fprintf(w, "%5d    %8s   %10.5f%s\n", s.Frame, s.PTS, s.Difference, suffix)
	}
	fmt.Fprintf(w, "Neighbor median: %.5f\n", r.Median)
	if r.Ratio != nil {
		fmt.Fprintf(w, "Join / median: %.2fx\n", *r.Ratio)
	} else {
		fmt.Fprintln(w, "Join / median: undefined (zero median)")
	}
	return nil
}
func main() {
	if e := run(os.Args[1:], os.Stdout); e != nil {
		fmt.Fprintln(os.Stderr, e)
		os.Exit(1)
	}
}
