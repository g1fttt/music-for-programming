package stream

import (
	"errors"
	"fmt"
	"io"
	"net/http"
	"sync"
)

// TODO: Lazy cache on disk
type FileResource struct {
	url string

	data        []byte
	dataStart   int64
	scratchData []byte

	size          int64
	currentPos    int64
	downloadedPos int64

	downloading bool
	closed      bool
	downloadErr error
	mtx         *sync.Mutex
	cond        *sync.Cond
}

const chunkSize = 1024 * 1024 // 1MB

func NewFileResource(url string, size int64) *FileResource {
	mtx := &sync.Mutex{}

	return &FileResource{
		url: url,

		data:        make([]byte, chunkSize*4),
		scratchData: make([]byte, chunkSize),

		size: size,

		mtx:  mtx,
		cond: sync.NewCond(mtx),
	}
}

func (f *FileResource) Read(p []byte) (n int, err error) {
	f.mtx.Lock()
	defer f.mtx.Unlock()

	if f.currentPos >= f.size || f.closed {
		return 0, io.EOF
	}

	n = min(int(f.size-f.currentPos), len(p), chunkSize)

	start := f.currentPos
	end := f.currentPos + int64(n)

	// Are we about to request more data than our 4mb buffer able to hold?
	//
	// If so, then copy what is left and has not been played yet to the start of the buffer,
	// erasing old and useless data in place.
	if start-f.dataStart >= chunkSize && f.downloadedPos >= start {
		copy(f.data, f.data[start-f.dataStart:f.downloadedPos-f.dataStart])
		f.dataStart = start
	}

	needsMore := end >= f.downloadedPos-(chunkSize/2)

	if needsMore && f.downloadedPos < f.size && !f.downloading {
		f.downloading = true

		reqStart := max(start, f.downloadedPos)
		reqEnd := min(max(end, reqStart+chunkSize), f.size)

		go f.requestNewData(reqStart, reqEnd)
	}

	for f.downloadedPos < end && !f.closed && f.downloadErr == nil {
		f.cond.Wait()
	}

	if f.closed {
		return 0, io.EOF
	}

	if f.downloadErr != nil {
		return 0, f.downloadErr
	}

	copy(p, f.data[start-f.dataStart:end-f.dataStart])

	f.currentPos += int64(n)

	return n, nil
}

func (f *FileResource) requestNewData(start, end int64) {
	err := RequestByteRange(f.url, start, f.scratchData[:end-start])

	f.mtx.Lock()
	defer f.mtx.Unlock()

	// Cleanup
	defer func() {
		f.downloading = false
		f.cond.Broadcast()
	}()

	if err != nil {
		f.downloadErr = err

		return
	}

	if f.closed {
		f.downloadErr = io.EOF

		return
	}

	copy(f.data[start-f.dataStart:end-f.dataStart], f.scratchData[:end-start])

	if end > f.downloadedPos {
		f.downloadedPos = end
	}
}

func (f *FileResource) Close() error {
	f.mtx.Lock()
	defer f.mtx.Unlock()

	f.closed = true
	f.data = nil
	f.cond.Broadcast()

	return nil
}

var httpClient = &http.Client{}

func RequestByteRange(url string, start int64, out []byte) error {
	if len(out) == 0 {
		return errors.New("Out buffer cannot be empty")
	}

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return err
	}

	rangeSize := int64(len(out) - 1)

	req.Header.Add("Range", fmt.Sprintf("bytes=%d-%d", start, start+rangeSize))

	resp, err := httpClient.Do(req)
	if err != nil {
		return err
	}

	defer resp.Body.Close()

	if resp.StatusCode != http.StatusPartialContent {
		return fmt.Errorf("HTTP error during byte range request: %s", resp.Status)
	}

	if _, err := io.ReadFull(resp.Body, out); err != nil {
		return err
	}

	return nil
}
