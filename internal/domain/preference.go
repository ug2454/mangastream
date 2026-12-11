package domain

type ReadingDirection string

const (
	DirectionLTR      ReadingDirection = "ltr"
	DirectionRTL      ReadingDirection = "rtl"
	DirectionVertical ReadingDirection = "vertical"
)

type PageLayout string

const (
	LayoutSinglePage PageLayout = "single"
	LayoutDoublePage PageLayout = "double"
	LayoutLongStrip  PageLayout = "longstrip"
)

type Theme string

const (
	ThemeLight  Theme = "light"
	ThemeDark   Theme = "dark"
	ThemeSystem Theme = "system"
)

// UserPreferences is serialised as JSONB in postgres.
// Adding new fields with zero-values is always backwards-compatible.
type UserPreferences struct {
	// Reader
	ReadingDirection ReadingDirection `json:"reading_direction"`
	PageLayout       PageLayout       `json:"page_layout"`
	PreloadPages     int              `json:"preload_pages"` // 0–5
	ZoomDefault      int              `json:"zoom_default"`  // 100 = 100%

	// Display
	Theme    Theme  `json:"theme"`
	Language string `json:"language"` // BCP 47: "en", "ja", "pt-BR"

	// Content filters
	ContentRatings []string `json:"content_ratings"`
	HideSpoilers   bool     `json:"hide_spoilers"`

	// Notifications (used later when email/push is added)
	NotifyNewChapter bool `json:"notify_new_chapter"`
	NotifyUpdates    bool `json:"notify_updates"`

	// Privacy — default conservative: opt-in, not opt-out
	ShowReadingHistory bool `json:"show_reading_history"`
	PublicProfile      bool `json:"public_profile"`
}

func DefaultPreferences() UserPreferences {
	return UserPreferences{
		ReadingDirection:   DirectionRTL,
		PageLayout:         LayoutSinglePage,
		PreloadPages:       2,
		ZoomDefault:        100,
		Theme:              ThemeSystem,
		Language:           "en",
		ContentRatings:     []string{string(RatingAllAges), string(RatingTeen)},
		HideSpoilers:       true,
		NotifyNewChapter:   false,
		NotifyUpdates:      false,
		ShowReadingHistory: false,
		PublicProfile:      false,
	}
}
