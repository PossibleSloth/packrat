package app_test

import (
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"github.com/mmcdole/gofeed"
	"github.com/possiblesloth/packrat/app"
)

const TEST_URL = "http://something.com/feed.xml"

func TestFeedUpdate(t *testing.T) {
	path := filepath.Join("testdata", "feed.xml")
	file, err := os.Open(path)
	if err != nil {
		t.Error("failed to open file")
	}
	defer file.Close()
	fp := gofeed.NewParser()
	feed, err := fp.Parse(file)
	if err != nil {
		t.Error("failed to parse feed file")
	}

	localDir := t.TempDir()

	jobs := make(chan app.Job, 5)

	wg := sync.WaitGroup{}
	wg.Add(1)
	go func() {
		for j := range jobs {
			if strings.Contains(j.Filename, "/") {
				t.Errorf("filename contained slash character: %s", j.Filename)
			}
		}
		wg.Done()
	}()

	app.UpdateFeed(feed, TEST_URL, localDir, "tombstone", jobs)
	close(jobs)
	wg.Wait()

	outfile, err := os.Open(filepath.Join(localDir, "my-brother-my-brother-and-me", "feed.xml"))
	if err != nil {
		t.Error(err)
	}

	newfeed, err := gofeed.NewParser().Parse(outfile)

	// test that all items were copied
	if len(feed.Items) != len(newfeed.Items) {
		t.Errorf("input and output feed had different numbers of items")
	}

	// test if link is set to given URL instead of value from feed
	if newfeed.Link != TEST_URL {
		t.Errorf("link was not set to input url")
	}
}
