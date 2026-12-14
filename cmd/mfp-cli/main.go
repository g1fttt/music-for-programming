package main

import (
	"log"
	"os"
	"path/filepath"

	"github.com/g1fttt/music-for-programming/player"
	"github.com/g1fttt/music-for-programming/rss"
	"github.com/g1fttt/music-for-programming/tui"
)

func main() {
	if err := player.InitConfigDir(); err != nil {
		panic(err)
	}

	logFilePath := filepath.Join(player.AppConfigPath, "log.txt")
	logFile, err := os.OpenFile(logFilePath, os.O_CREATE|os.O_WRONLY, 0666)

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
