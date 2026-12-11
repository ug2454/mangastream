package domain

import "time"

type MangaStatus string

const (
	MangaOngoing   MangaStatus = "ongoing"
	MangaCompleted MangaStatus = "completed"
	MangaHiatus    MangaStatus = "hiatus"
	MangaCancelled MangaStatus = "cancelled"
)

type ContentRating string

const (
	RatingAllAges ContentRating = "all_ages"
	RatingTeen    ContentRating = "teen"
	RatingMature  ContentRating = "mature"
	RatingExplicit ContentRating = "explicit"
)

type Translation struct {
	ID     string
	Label  string
	Author string
	Type   string // "official" | "fan"
	Pages  []string
}

type Chapter struct {
	ID           string
	Number       float64
	Title        string
	Translations []Translation
	PublishedAt  *time.Time
}

type Manga struct {
	ID          string
	Slug        string
	Title       string
	Author      string
	Artist      string
	Cover       string
	Genre       []string
	Status      MangaStatus
	Rating      ContentRating
	Description string
	AvgRating   float64
	Views       string
	Chapters    []Chapter
	PublisherID string
	IsPublished bool
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

// MangaFilter is used when querying the catalog.
type MangaFilter struct {
	Genre  string
	Status MangaStatus
	Query  string // full-text search
	Limit  int
	Offset int
}
