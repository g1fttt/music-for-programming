package stream

import (
	"fmt"
	"io"
	"net/http"
)

// TODO: Lazy cache
type FileResource struct {
	url string

	data []byte

	size          int64
	currentPos    int64
	downloadedPos int64
}

func NewFileResource(url string, size int64) *FileResource {
	return &FileResource{
		url: url,

		data: make([]byte, size),

		size:          size,
		currentPos:    0,
		downloadedPos: 0,
	}
}

func (f *FileResource) Read(p []byte) (n int, err error) {
	if f.currentPos >= f.size {
		return 0, io.EOF
	}

	n = min(int(f.size-f.currentPos), len(p))
	n64 := int64(n)

	start := f.currentPos
	end := f.currentPos + n64

	// Out of data. Must download more.
	if end > f.downloadedPos {
		const chunkSize = 1024 * 1024 // 1MB

		reqStart := max(start, f.downloadedPos)
		reqEnd := min(max(end, reqStart+chunkSize), f.size)

		byteRange, err := requestByteRange(f.url, reqStart, reqEnd)
		if err != nil {
			return 0, err
		}

		copy(f.data[reqStart:reqEnd], byteRange)

		if reqEnd > f.downloadedPos {
			f.downloadedPos = reqEnd
		}
	}

	copy(p, f.data[start:end])

	f.currentPos += n64

	return n, nil
}

func (f *FileResource) Close() error {
	f.data = nil

	return nil
}

func (f *FileResource) Size() int64 {
	return f.size
}

func requestByteRange(url string, start, end int64) ([]byte, error) {
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, err
	}

	req.Header.Add("Range", fmt.Sprintf("bytes=%d-%d", start, end))

	client := &http.Client{}

	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}

	defer resp.Body.Close()

	if resp.StatusCode != http.StatusPartialContent && resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("HTTP error during byte range request: %s", resp.Status)
	}

	byteRange, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	return byteRange, nil
}
