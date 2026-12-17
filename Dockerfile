FROM golang:1.25-alpine AS build
WORKDIR /src
COPY go.mod main.go main_test.go doc.go ./
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /bin/video-seam-checker .

FROM jrottenberg/ffmpeg@sha256:1927b750440a9a0ed903bc6874f2af4056e901b0c5a98d219a8e3ed5b8c4db2c
COPY --from=build /bin/video-seam-checker /usr/local/bin/video-seam-checker
COPY go.mod main.go main_test.go doc.go Dockerfile README.md LICENSE /opt/video-seam-checker/src/
WORKDIR /tmp
USER 65532:65532
ENTRYPOINT ["/usr/local/bin/video-seam-checker"]
CMD ["--help"]
