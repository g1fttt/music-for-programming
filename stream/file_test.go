package stream

import "testing"

func TestFileRequestNext(t *testing.T) {
	// file := NewFile("https://datashat.net/music_for_programming_68-no_data_available.mp3")
	//
	// const chunkSize = 4096
	//
	// chunk, err := file.RequestNext(chunkSize)
	// if err != nil {
	// 	t.Error(err)
	// }
	//
	// if !bytes.Equal(file.data, chunk) {
	// 	t.Errorf("File data and retrivied chunk are not equal")
	// }
	//
	// chunk, err = file.RequestNext(chunkSize)
	// if err != nil {
	// 	t.Error(err)
	// }
	//
	// firstChunk := file.data[:chunkSize]
	// if bytes.Equal(firstChunk, chunk) {
	// 	t.Errorf("Duplication detected")
	// }
	//
	// fileSize := len(file.data)
	//
	// if fileSize != chunkSize*2 {
	// 	t.Errorf("Invalid data size: %d != %d", fileSize, chunkSize*2)
	// }
}
