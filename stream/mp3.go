package stream

import (
	"bytes"
	"encoding/binary"
	"errors"
)

type Mp3Resource struct {
	file *FileResource
	// In seconds
	length uint32
}

func NewMp3Resource(url string, size int64) (mp3 *Mp3Resource, err error) {
	file := NewFileResource(url, size)

	totalAudioFrames, err := totalAudioFrames(file.url)
	if err != nil {
		return nil, err
	}

	return &Mp3Resource{
		file:   file,
		length: framesToSeconds(totalAudioFrames),
	}, nil
}

func (m *Mp3Resource) Read(p []byte) (n int, err error) {
	return m.file.Read(p)
}

func (m *Mp3Resource) Close() error {
	return m.file.Close()
}

// Returns the audio length in seconds
func (m *Mp3Resource) Length() uint32 {
	return m.length
}

func id3v2TagSize(url string) (size int64, err error) {
	id3v2 := make([]byte, 10)

	if err := RequestByteRange(url, 0, id3v2); err != nil {
		return 0, err
	}

	if string(id3v2[:3]) != "ID3" {
		return 0, nil
	}

	size = (int64(id3v2[6]) << 21) |
		(int64(id3v2[7]) << 14) |
		(int64(id3v2[8]) << 7) |
		int64(id3v2[9])

	return size, nil
}

func totalAudioFrames(url string) (uint32, error) {
	id3v2TagSize, err := id3v2TagSize(url)
	if err != nil {
		return 0, err
	}

	byteRange := make([]byte, id3v2TagSize)

	if err := RequestByteRange(url, id3v2TagSize, byteRange); err != nil {
		return 0, err
	}

	headerIndex := -1

	if index := bytes.Index(byteRange, []byte("Xing")); index != -1 {
		headerIndex = index
	} else if index := bytes.Index(byteRange, []byte("Info")); index != -1 {
		headerIndex = index
	}

	if headerIndex == -1 {
		return 0, errors.New("headerIndex == -1")
	}

	flags := binary.BigEndian.Uint32(byteRange[headerIndex+4 : headerIndex+8])

	if flags&1 == 0 {
		return 0, errors.New("flags&1 == 0")
	}

	totalFrames := binary.BigEndian.Uint32(byteRange[headerIndex+8 : headerIndex+12])
	totalAudioFrames := totalFrames - 1

	return totalAudioFrames, nil
}

// TODO: Parse info directly from an audio file
func framesToSeconds(frames uint32) uint32 {
	return frames * 1152 / 44100
}
