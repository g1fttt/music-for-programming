package stream

import "testing"

func TestLameInfoTotalAudioFrames(t *testing.T) {
	totalAudioFrames, err := totalAudioFrames("https://datashat.net/music_for_programming_77-phonaut.mp3")
	if err != nil {
		t.Fatal(err)
	}

	expectedAudioFrames := uint32(7200 /* seconds */ * 44100 / 1152)

	if totalAudioFrames != expectedAudioFrames {
		t.Fatalf("Expected %d. Got %d", expectedAudioFrames, totalAudioFrames)
	}
}
