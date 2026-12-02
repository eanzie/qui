// Copyright (c) 2025-2026, s0up and the autobrr contributors.
// SPDX-License-Identifier: GPL-2.0-or-later

package arr

type SonarrSeriesResponse struct {
	ID               int    `json:"id"`
	Title            string `json:"title"`
	Path             string `json:"path"`
	TVDbID           int    `json:"tvdbId"`
	IMDbID           string `json:"imdbId"`
	QualityProfileID int    `json:"qualityProfileId"`
}

type SonarrEpisodeFileResponse struct {
	ID                int    `json:"id"`
	SeriesID          int    `json:"seriesId"`
	SeasonNumber      int    `json:"seasonNumber"`
	RelativePath      string `json:"relativePath"`
	Path              string `json:"path"`
	Size              int64  `json:"size"`
	SceneName         string `json:"sceneName"`
	ReleaseGroup      string `json:"releaseGroup"`
	CustomFormatScore int    `json:"customFormatScore"`
}

type SonarrEpisodeResponse struct {
	ID            int  `json:"id"`
	SeriesID      int  `json:"seriesId"`
	EpisodeFileID int  `json:"episodeFileId"`
	SeasonNumber  int  `json:"seasonNumber"`
	EpisodeNumber int  `json:"episodeNumber"`
	Monitored     bool `json:"monitored"`
}

type SonarrHistoryRecord struct {
	ID            int    `json:"id"`
	EpisodeID     int    `json:"episodeId"`
	SeriesID      int    `json:"seriesId"`
	SourceTitle   string `json:"sourceTitle"`
	EventType     string `json:"eventType"`
	EpisodeFileID int    `json:"episodeFileId,omitempty"`
}

type RadarrMovieResponse struct {
	ID               int                    `json:"id"`
	Title            string                 `json:"title"`
	Path             string                 `json:"path"`
	TMDbID           int                    `json:"tmdbId"`
	IMDbID           string                 `json:"imdbId"`
	HasFile          bool                   `json:"hasFile"`
	QualityProfileID int                    `json:"qualityProfileId"`
	MovieFile        *RadarrMovieFileInline `json:"movieFile,omitempty"`
}

type RadarrMovieFileInline struct {
	ID                int    `json:"id"`
	RelativePath      string `json:"relativePath"`
	Path              string `json:"path"`
	Size              int64  `json:"size"`
	SceneName         string `json:"sceneName"`
	ReleaseGroup      string `json:"releaseGroup"`
	CustomFormatScore int    `json:"customFormatScore"`
}

type RadarrMovieFileResponse struct {
	ID                int `json:"id"`
	MovieID           int `json:"movieId"`
	CustomFormatScore int `json:"customFormatScore"`
}

type RadarrHistoryRecord struct {
	ID          int    `json:"id"`
	MovieID     int    `json:"movieId"`
	SourceTitle string `json:"sourceTitle"`
	EventType   string `json:"eventType"`
}

type QualityProfileResponse struct {
	ID                int    `json:"id"`
	Name              string `json:"name"`
	MinFormatScore    int    `json:"minFormatScore"`
	CutoffFormatScore int    `json:"cutoffFormatScore"`
	UpgradeAllowed    bool   `json:"upgradeAllowed"`
}

type TagResponse struct {
	ID    int    `json:"id"`
	Label string `json:"label"`
}

type CommandResponse struct {
	ID     int    `json:"id"`
	Name   string `json:"name"`
	Status string `json:"status"`
}
