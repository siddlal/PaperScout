package models

import "time"

type Paper struct {
	ID          string    `json:"id"`
	Title       string    `json:"title"`
	Authors     string    `json:"author"`
	Summary     string    `json:"summary"`
	Source      string    `json:"source"`
	URL         string    `json:"url"`
	PublishedAt time.Time `json:"published_at"`
}
