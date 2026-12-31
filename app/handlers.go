package app

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"os"
	"path"
	"time"
)

func handleUpdateFeed(logger *slog.Logger, config Config, jobs chan<- Job) http.Handler {
	return http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			body := struct {
				URL string
			}{}
			err := json.NewDecoder(r.Body).Decode(&body)
			if err != nil {
				logger.Error("unable to decode request", "error", err.Error())
			}

			// TODO make sure URL is valid
			logger.Info("got request to update URL", "URL", body.URL)
			err = updateFeedFromURL(body.URL, config.StaticDir, config.ServerHost, jobs)
			if err != nil {
				logger.Error("error updating feed", "error", err.Error())
				w.Write([]byte("error"))
				w.WriteHeader(http.StatusBadRequest)
				return
			}
			w.WriteHeader(http.StatusAccepted)
		},
	)
}

func handleUpdateAll(logger *slog.Logger, config Config, jobs chan<- Job) http.Handler {
	return http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {

			feeds, err := os.ReadDir(config.StaticDir)
			if err != nil {
				logger.Error("error reading feeds", "error", err.Error())
				w.Write([]byte("error"))
				w.WriteHeader(http.StatusBadRequest)
				return
			}

			for _, feed := range feeds {
				if !feed.IsDir() {
					continue
				}

				err = updateFeedFromFile(
					path.Join(config.StaticDir, feed.Name(), "feed.xml"),
					config.StaticDir,
					config.ServerHost,
					jobs,
				)

				if err != nil {
					logger.Error("error updating feed", "error", err.Error(), "feed", feed.Name())
				}
			}
			w.WriteHeader(http.StatusAccepted)
		},
	)
}

func handleGetStatus(logger *slog.Logger, jobs chan<- Job) http.Handler {
	return http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			logger.Info("got status request")
			downloadQueueLen := len(jobs)

			responseBody := struct {
				DownloadQueueLen int `json:"download_queue_len"`
			}{
				DownloadQueueLen: downloadQueueLen,
			}
			err := json.NewEncoder(w).Encode(&responseBody)
			if err != nil {
				logger.Error("unable to encode response", "error", err.Error())
			}
		},
	)
}

func handleStream(config Config) http.Handler {
	return http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {

			feed := r.PathValue("feed")
			file, err := getRandomFeedFile(feed, config.StaticDir)
			if err != nil {
				http.Error(w, "Feed not found", http.StatusNotFound)
				return
			}
			defer file.Close()

			w.Header().Set("Content-Type", "audio/mpeg")

			http.ServeContent(w, r, feed+".mp3", time.Time{}, file)

		},
	)
}

func handleHealthzPlease(logger *slog.Logger) http.Handler {
	return http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			logger.Info("got request for healthcheck")
			w.Write([]byte("OK"))
		},
	)
}
