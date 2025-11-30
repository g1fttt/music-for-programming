package rss

import "github.com/mmcdole/gofeed"

func ParseURL(url string) (*gofeed.Feed, error) {
	return gofeed.NewParser().ParseURL(url)
}
