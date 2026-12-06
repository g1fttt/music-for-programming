package main

import (
	"log"
	"os"

	"github.com/g1fttt/music-for-programming/player"
	"github.com/g1fttt/music-for-programming/rss"
	"github.com/g1fttt/music-for-programming/tui"
)

func main() {
	logFile, err := os.OpenFile("log.txt", os.O_CREATE|os.O_WRONLY, 0666)
	if err != nil {
		panic("Log file initialization failed")
	}

	log.SetOutput(logFile)
	log.SetFlags(log.Ldate | log.Ltime | log.Lshortfile)

	if err := player.ReadOrCreateConfig(); err != nil {
		panic(err)
	}
	defer player.SaveConfig()

	rssFeed, err := rss.ParseURL("https://musicforprogramming.net/rss.xml")
	if err != nil {
		panic(err)
	}

	p := tui.New(rssFeed)
	if _, err := p.Run(); err != nil {
		panic(err)
	}
}
