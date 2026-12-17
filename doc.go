// Command video-seam-checker compares six frames around a cut or video extension.
// It uses FFmpeg locally and writes a text or JSON report, plus an optional
// PNG contact sheet. It requires ffmpeg on PATH.
//
// # Find the join
//
// Count the frames retained from the original clip. Use this count as the
// zero-based index of the first new frame. For example, if a five-second clip
// extended with [Video Extend] retains all 150 original frames at 30 fps,
// compare frames 149 and 150 in the combined file.
//
//	video-seam-checker --frame 150 --strip seam.png clip.mp4
//	video-seam-checker --frame 150 --json clip.mp4
//
// The top row of seam.png shows frames 147–149. The bottom row shows frames
// 150–152. Compare the top-right and bottom-left images to check alignment.
// For variable frame rates, use the actual frame count at the cut.
// The command reads the first video stream excluding attached pictures.
//
// # Reproduce a motion jump
//
//	video-seam-checker --demo
//
// A white rectangle moves two pixels per frame. At frame 150 it travels an
// extra 24 pixels. The luma difference rises to 13 times the local median.
// The example uses a synthetic test pattern and requires no input file.
//
// # Interpret the report
//
// FFmpeg's [signalstats] filter computes YDIF, the mean absolute luma
// difference from the preceding frame. For a join at N, the command reports
// N-3 through N+2 and compares the YDIF at N with the median of the other
// five measurements. N must be at least 4 so the first sample has a predecessor.
//
// A zero median gives a null join_to_median in JSON. Lighting changes and
// intentional cuts can also raise the ratio. Inspect the frames before
// deciding whether the transition needs work.
//
// [Video Extend]: https://video-extend.com/
// [signalstats]: https://ffmpeg.org/ffmpeg-filters.html#signalstats
package main
