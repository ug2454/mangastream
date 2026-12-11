// Package mock provides in-memory store implementations for development.
// Wire these in when DATABASE_URL is not set.
package mock

import (
	"context"
	"strings"

	"mangastream/internal/domain"
	"mangastream/internal/store"
)

// Compile-time interface check.
var _ store.MangaStore = (*MangaStore)(nil)

type MangaStore struct {
	catalog []domain.Manga
}

func NewMangaStore() *MangaStore {
	return &MangaStore{catalog: seedCatalog()}
}

func (s *MangaStore) List(_ context.Context, filter domain.MangaFilter) ([]domain.Manga, error) {
	var out []domain.Manga
	for _, m := range s.catalog {
		if filter.Genre != "" && !hasGenre(m, filter.Genre) {
			continue
		}
		if filter.Query != "" {
			q := strings.ToLower(filter.Query)
			if !strings.Contains(strings.ToLower(m.Title), q) &&
				!strings.Contains(strings.ToLower(m.Author), q) {
				continue
			}
		}
		out = append(out, m)
	}
	return out, nil
}

func (s *MangaStore) GetBySlug(_ context.Context, slug string) (*domain.Manga, error) {
	for i := range s.catalog {
		if s.catalog[i].Slug == slug {
			return &s.catalog[i], nil
		}
	}
	return nil, domain.ErrNotFound
}

func (s *MangaStore) GetChapter(_ context.Context, mangaSlug, chapterID string) (*domain.Manga, *domain.Chapter, error) {
	manga, err := s.GetBySlug(context.Background(), mangaSlug)
	if err != nil {
		return nil, nil, err
	}
	for i := range manga.Chapters {
		if manga.Chapters[i].ID == chapterID {
			return manga, &manga.Chapters[i], nil
		}
	}
	return nil, nil, domain.ErrNotFound
}

// ── Helpers ───────────────────────────────────────────────────────────────────

func hasGenre(m domain.Manga, genre string) bool {
	for _, g := range m.Genre {
		if strings.EqualFold(g, genre) {
			return true
		}
	}
	return false
}

func mockPages(seed string, count int) []string {
	pages := make([]string, count)
	for i := range pages {
		pages[i] = "https://picsum.photos/seed/" + seed + string(rune('a'+i)) + "/800/1200"
	}
	return pages
}

func seedCatalog() []domain.Manga {
	return []domain.Manga{
		{
			Slug: "steel-dawn", Title: "Steel Dawn",
			Author: "Kenji Mori", Artist: "Kenji Mori",
			Cover:       "https://picsum.photos/seed/steeldawn/300/420",
			Genre:       []string{"Action", "Sci-Fi", "Mecha"},
			Status:      domain.MangaOngoing,
			Rating:      domain.RatingTeen,
			AvgRating:   4.8, Views: "2.4M",
			Description: "In a world where humanity has expanded to the stars, a lone mech pilot discovers an ancient alien weapon that could either save or destroy the galaxy.",
			IsPublished: true,
			Chapters: []domain.Chapter{
				{ID: "ch1", Number: 1, Title: "The Awakening", Translations: []domain.Translation{
					{ID: "official-en", Label: "English (Official)", Author: "Viz Media", Type: "official", Pages: mockPages("steeldawnch1", 18)},
					{ID: "fan-en-hq", Label: "English (Fan — HighQualScans)", Author: "HighQualScans", Type: "fan", Pages: mockPages("steeldawnch1fan", 18)},
					{ID: "fan-es", Label: "Spanish (Fan — MangaES)", Author: "MangaES Team", Type: "fan", Pages: mockPages("steeldawnch1es", 18)},
				}},
				{ID: "ch2", Number: 2, Title: "Iron Resolve", Translations: []domain.Translation{
					{ID: "official-en", Label: "English (Official)", Author: "Viz Media", Type: "official", Pages: mockPages("steeldawnch2", 20)},
					{ID: "fan-en-hq", Label: "English (Fan — HighQualScans)", Author: "HighQualScans", Type: "fan", Pages: mockPages("steeldawnch2fan", 20)},
				}},
				{ID: "ch3", Number: 3, Title: "Broken Skies", Translations: []domain.Translation{
					{ID: "official-en", Label: "English (Official)", Author: "Viz Media", Type: "official", Pages: mockPages("steeldawnch3", 22)},
				}},
			},
		},
		{
			Slug: "hollow-roots", Title: "Hollow Roots",
			Author: "Yuki Tanaka", Artist: "Sora Imai",
			Cover:       "https://picsum.photos/seed/hollowroots/300/420",
			Genre:       []string{"Fantasy", "Adventure", "Drama"},
			Status:      domain.MangaOngoing,
			Rating:      domain.RatingAllAges,
			AvgRating:   4.6, Views: "1.8M",
			Description: "A young herbalist ventures into the Hollow Forest — a place where memories grow on trees and the past is never truly gone.",
			IsPublished: true,
			Chapters: []domain.Chapter{
				{ID: "ch1", Number: 1, Title: "Into the Forest", Translations: []domain.Translation{
					{ID: "official-en", Label: "English (Official)", Author: "Kodansha", Type: "official", Pages: mockPages("hollowrootsch1", 16)},
					{ID: "fan-en", Label: "English (Fan — ForestScans)", Author: "ForestScans", Type: "fan", Pages: mockPages("hollowrootsch1fan", 16)},
					{ID: "fan-fr", Label: "French (Fan — MangaFR)", Author: "MangaFR Crew", Type: "fan", Pages: mockPages("hollowrootsch1fr", 16)},
					{ID: "fan-de", Label: "German (Fan — MangaDE)", Author: "MangaDE", Type: "fan", Pages: mockPages("hollowrootsch1de", 16)},
				}},
				{ID: "ch2", Number: 2, Title: "The Weeping Tree", Translations: []domain.Translation{
					{ID: "official-en", Label: "English (Official)", Author: "Kodansha", Type: "official", Pages: mockPages("hollowrootsch2", 18)},
					{ID: "fan-en", Label: "English (Fan — ForestScans)", Author: "ForestScans", Type: "fan", Pages: mockPages("hollowrootsch2fan", 18)},
				}},
			},
		},
		{
			Slug: "neon-ghost", Title: "Neon Ghost",
			Author: "Rin Sasaki", Artist: "Rin Sasaki",
			Cover:       "https://picsum.photos/seed/neonghost/300/420",
			Genre:       []string{"Cyberpunk", "Mystery", "Thriller"},
			Status:      domain.MangaCompleted,
			Rating:      domain.RatingMature,
			AvgRating:   4.9, Views: "5.1M",
			Description: "A detective with the ability to see digital ghosts — echoes of the dead trapped in the city's network — hunts a serial killer who targets the already-dead.",
			IsPublished: true,
			Chapters: []domain.Chapter{
				{ID: "ch1", Number: 1, Title: "Ghost Signal", Translations: []domain.Translation{
					{ID: "official-en", Label: "English (Official)", Author: "Shonen Jump", Type: "official", Pages: mockPages("neonghostch1", 24)},
					{ID: "fan-en", Label: "English (Fan — NeonScans)", Author: "NeonScans", Type: "fan", Pages: mockPages("neonghostch1fan", 24)},
					{ID: "fan-pt", Label: "Portuguese (Fan — BRScans)", Author: "BRScans", Type: "fan", Pages: mockPages("neonghostch1pt", 24)},
				}},
				{ID: "ch2", Number: 2, Title: "Dead Frequency", Translations: []domain.Translation{
					{ID: "official-en", Label: "English (Official)", Author: "Shonen Jump", Type: "official", Pages: mockPages("neonghostch2", 22)},
					{ID: "fan-en", Label: "English (Fan — NeonScans)", Author: "NeonScans", Type: "fan", Pages: mockPages("neonghostch2fan", 22)},
				}},
			},
		},
		{
			Slug: "ember-crown", Title: "Ember Crown",
			Author: "Hana Fujiwara", Artist: "Taro Nishi",
			Cover:       "https://picsum.photos/seed/embercrown/300/420",
			Genre:       []string{"Fantasy", "Romance", "Political"},
			Status:      domain.MangaOngoing,
			Rating:      domain.RatingTeen,
			AvgRating:   4.5, Views: "3.2M",
			Description: "A commoner girl is accidentally crowned queen of a dying kingdom and must navigate court intrigue, scheming nobles, and an unexpected romance.",
			IsPublished: true,
			Chapters: []domain.Chapter{
				{ID: "ch1", Number: 1, Title: "The Wrong Crown", Translations: []domain.Translation{
					{ID: "official-en", Label: "English (Official)", Author: "Square Enix", Type: "official", Pages: mockPages("embercrown1", 20)},
					{ID: "fan-en", Label: "English (Fan — RoyalScans)", Author: "RoyalScans", Type: "fan", Pages: mockPages("embercrown1fan", 20)},
				}},
			},
		},
		{
			Slug: "salt-tide", Title: "Salt & Tide",
			Author: "Mao Ishikawa", Artist: "Mao Ishikawa",
			Cover:       "https://picsum.photos/seed/salttide/300/420",
			Genre:       []string{"Slice of Life", "Drama", "Coming of Age"},
			Status:      domain.MangaCompleted,
			Rating:      domain.RatingAllAges,
			AvgRating:   4.7, Views: "900K",
			Description: "A quiet story about a fisherman's daughter spending her last summer in her seaside hometown before leaving for the city.",
			IsPublished: true,
			Chapters: []domain.Chapter{
				{ID: "ch1", Number: 1, Title: "Last Summer", Translations: []domain.Translation{
					{ID: "official-en", Label: "English (Official)", Author: "Manga UP!", Type: "official", Pages: mockPages("salttidech1", 14)},
					{ID: "fan-en", Label: "English (Fan — TideScans)", Author: "TideScans", Type: "fan", Pages: mockPages("salttidech1fan", 14)},
				}},
			},
		},
		{
			Slug: "zero-protocol", Title: "Zero Protocol",
			Author: "Daisuke Kato", Artist: "Yuna Abe",
			Cover:       "https://picsum.photos/seed/zeroprotocol/300/420",
			Genre:       []string{"Action", "Military", "Sci-Fi"},
			Status:      domain.MangaOngoing,
			Rating:      domain.RatingMature,
			AvgRating:   4.4, Views: "1.1M",
			Description: "An elite black ops team discovers their most dangerous mission was designed to kill them. Now they fight through a conspiracy that goes all the way to the top.",
			IsPublished: true,
			Chapters: []domain.Chapter{
				{ID: "ch1", Number: 1, Title: "Black Site", Translations: []domain.Translation{
					{ID: "official-en", Label: "English (Official)", Author: "Viz Media", Type: "official", Pages: mockPages("zeroproch1", 19)},
					{ID: "fan-en", Label: "English (Fan — ZeroScans)", Author: "ZeroScans", Type: "fan", Pages: mockPages("zeroproch1fan", 19)},
				}},
			},
		},
	}
}
