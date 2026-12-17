# Video Seam Checker

Inspect the six frames around a cut, splice or AI video extension. The tool reports the mean absolute difference in luma between each frame and its predecessor. It can also save a two-row PNG so you can inspect the join visually.

## Install the command

With Go 1.24+ and FFmpeg on your PATH, install the command and run a test without downloading a video.

```sh
go install github.com/Rhodri-hc/video-seam-checker@v1.0.0
video-seam-checker --demo
video-seam-checker --frame 150 --json clip.mp4
```

The command uses the local `ffmpeg` executable. Make sure the Go bin directory (`go env GOBIN`, or `$(go env GOPATH)/bin` by default) is on your PATH. You can also run `go run . --demo` from a source checkout.

See the [Go command documentation](https://pkg.go.dev/github.com/Rhodri-hc/video-seam-checker) or use the [Linux/amd64 Docker image](https://hub.docker.com/r/rhodrihc/video-seam-checker). No API key or network access is required at runtime.

## Try a reproducible jump

```sh
docker run --rm --network none rhodrihc/video-seam-checker:1.0.0 --demo
```

The demo moves a white rectangle two pixels per frame. At frame 150 it advances an extra 24 pixels. The measurement rises from 0.45625 to 5.93125 for that frame, then returns to 0.45625. The reported ratio is **13.00x**. Without the extra displacement the ratio is **1.00x**.

## Check an extended clip

Suppose you used [Video Extend](https://video-extend.com/) to continue a five-second tracking shot. If the final video retains the original 150 frames at 30 fps, frame 149 is the last original frame and frame 150 is the first new one. Use the combined file, including the original footage.

Put the video in the current directory as `clip.mp4`. These commands use a POSIX shell and run as your local user so the output is writable.

```sh
docker run --rm --network none --user "$(id -u):$(id -g)" -v "$PWD:/data" rhodrihc/video-seam-checker:1.0.0 --frame 150 --strip /data/seam.png /data/clip.mp4
```

Open `seam.png` and compare the top-right frame with the bottom-left frame. Look for changes in subject position, edge detail or camera direction. Existing PNGs are never overwritten.

For a machine-readable report, mount the input directory read-only.

```sh
docker run --rm --network none -v "$PWD:/data:ro" rhodrihc/video-seam-checker:1.0.0 --frame 150 --json /data/clip.mp4
```

## Reading the result

- `--frame N` identifies the first frame after the join, counting from zero. Use N ≥ 4 and include at least three frames from N onward. Put flags before the input path.
- The six samples cover N−3 through N+2. Each YDIF value uses the preceding frame. The reference is the median of the other five samples.
- `join_to_median` is null when the reference is zero. A very small reference can produce a large ratio. Exposure changes, cuts and camera movement can also cause spikes.
- For variable frame rates, identify the actual join frame in the exported file. Multiplying seconds by a nominal frame rate can give the wrong index.

## Implementation

The Go command calls FFmpeg locally. Source code, tests and the Dockerfile are included under `/opt/video-seam-checker/src`. The sample uses generated geometry. No customer footage is included.

The base image is [jrottenberg/ffmpeg](https://hub.docker.com/r/jrottenberg/ffmpeg). See the [FFmpeg signalstats reference](https://ffmpeg.org/ffmpeg-filters.html#signalstats) for the definition of YDIF. The demo and image run without a connection to any video generation service.

## Test from source

Run `go test -v ./...` with FFmpeg installed to run the integration test. It generates a synthetic clip, checks the six samples and the 13x ratio, and verifies that an existing PNG is preserved.

## License

The Go code and accompanying documentation are distributed under the [MIT License](LICENSE). FFmpeg and the base container image retain their own licenses.
