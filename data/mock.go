package data

type Translation struct {
	ID     string
	Label  string
	Author string
	Type   string // "official" or "fan"
	Pages  []string
}

type Chapter struct {
	ID           string
	Number       float64
	Title        string
	Translations []Translation
}

type Manga struct {
	ID          string
	Title       string
	Author      string
	Artist      string
	Cover       string
	Genre       []string
	Status      string
	Description string
	Rating      float64
	Views       string
	Chapters    []Chapter
}

var Catalog = []Manga{
	{
		ID:     "steel-dawn",
		Title:  "Steel Dawn",
		Author: "Kenji Mori",
		Artist: "Kenji Mori",
		Cover:  "https://picsum.photos/seed/steeldawn/300/420",
		Genre:  []string{"Action", "Sci-Fi", "Mecha"},
		Status: "Ongoing",
		Rating: 4.8,
		Views:  "2.4M",
		Description: "In a world where humanity has expanded to the stars, a lone mech pilot discovers an ancient alien weapon that could either save or destroy the galaxy. An epic space opera blending cutting-edge mech battles with deep philosophical questions about what it means to be human.",
		Chapters: []Chapter{
			{
				ID: "ch1", Number: 1, Title: "The Awakening",
				Translations: []Translation{
					{ID: "official-en", Label: "English (Official)", Author: "Viz Media", Type: "official", Pages: mockPages("steeldawn", "ch1", 18)},
					{ID: "fan-en-hq", Label: "English (Fan — HighQualScans)", Author: "HighQualScans", Type: "fan", Pages: mockPages("steeldawn", "ch1", 18)},
					{ID: "fan-es", Label: "Spanish (Fan — MangaES)", Author: "MangaES Team", Type: "fan", Pages: mockPages("steeldawn", "ch1", 18)},
				},
			},
			{
				ID: "ch2", Number: 2, Title: "Iron Resolve",
				Translations: []Translation{
					{ID: "official-en", Label: "English (Official)", Author: "Viz Media", Type: "official", Pages: mockPages("steeldawn", "ch2", 20)},
					{ID: "fan-en-hq", Label: "English (Fan — HighQualScans)", Author: "HighQualScans", Type: "fan", Pages: mockPages("steeldawn", "ch2", 20)},
				},
			},
			{
				ID: "ch3", Number: 3, Title: "Broken Skies",
				Translations: []Translation{
					{ID: "official-en", Label: "English (Official)", Author: "Viz Media", Type: "official", Pages: mockPages("steeldawn", "ch3", 22)},
				},
			},
		},
	},
	{
		ID:     "hollow-roots",
		Title:  "Hollow Roots",
		Author: "Yuki Tanaka",
		Artist: "Sora Imai",
		Cover:  "https://picsum.photos/seed/hollowroots/300/420",
		Genre:  []string{"Fantasy", "Adventure", "Drama"},
		Status: "Ongoing",
		Rating: 4.6,
		Views:  "1.8M",
		Description: "A young herbalist ventures into the Hollow Forest — a place where memories grow on trees and the past is never truly gone. A breathtaking fantasy manga about grief, healing, and the courage to move forward.",
		Chapters: []Chapter{
			{
				ID: "ch1", Number: 1, Title: "Into the Forest",
				Translations: []Translation{
					{ID: "official-en", Label: "English (Official)", Author: "Kodansha", Type: "official", Pages: mockPages("hollowroots", "ch1", 16)},
					{ID: "fan-en-forestscans", Label: "English (Fan — ForestScans)", Author: "ForestScans", Type: "fan", Pages: mockPages("hollowroots", "ch1", 16)},
					{ID: "fan-fr", Label: "French (Fan — MangaFR)", Author: "MangaFR Crew", Type: "fan", Pages: mockPages("hollowroots", "ch1", 16)},
					{ID: "fan-de", Label: "German (Fan — MangaDE)", Author: "MangaDE", Type: "fan", Pages: mockPages("hollowroots", "ch1", 16)},
				},
			},
			{
				ID: "ch2", Number: 2, Title: "The Weeping Tree",
				Translations: []Translation{
					{ID: "official-en", Label: "English (Official)", Author: "Kodansha", Type: "official", Pages: mockPages("hollowroots", "ch2", 18)},
					{ID: "fan-en-forestscans", Label: "English (Fan — ForestScans)", Author: "ForestScans", Type: "fan", Pages: mockPages("hollowroots", "ch2", 18)},
				},
			},
		},
	},
	{
		ID:     "neon-ghost",
		Title:  "Neon Ghost",
		Author: "Rin Sasaki",
		Artist: "Rin Sasaki",
		Cover:  "https://picsum.photos/seed/neonghost/300/420",
		Genre:  []string{"Cyberpunk", "Mystery", "Thriller"},
		Status: "Completed",
		Rating: 4.9,
		Views:  "5.1M",
		Description: "A detective with the ability to see digital ghosts — echoes of the dead trapped in the city's network — hunts a serial killer who targets the already-dead. A noir cyberpunk masterpiece.",
		Chapters: []Chapter{
			{
				ID: "ch1", Number: 1, Title: "Ghost Signal",
				Translations: []Translation{
					{ID: "official-en", Label: "English (Official)", Author: "Shonen Jump", Type: "official", Pages: mockPages("neonghost", "ch1", 24)},
					{ID: "fan-en-neonscans", Label: "English (Fan — NeonScans)", Author: "NeonScans", Type: "fan", Pages: mockPages("neonghost", "ch1", 24)},
					{ID: "fan-pt", Label: "Portuguese (Fan — BRScans)", Author: "BRScans", Type: "fan", Pages: mockPages("neonghost", "ch1", 24)},
				},
			},
			{
				ID: "ch2", Number: 2, Title: "Dead Frequency",
				Translations: []Translation{
					{ID: "official-en", Label: "English (Official)", Author: "Shonen Jump", Type: "official", Pages: mockPages("neonghost", "ch2", 22)},
					{ID: "fan-en-neonscans", Label: "English (Fan — NeonScans)", Author: "NeonScans", Type: "fan", Pages: mockPages("neonghost", "ch2", 22)},
				},
			},
		},
	},
	{
		ID:     "ember-crown",
		Title:  "Ember Crown",
		Author: "Hana Fujiwara",
		Artist: "Taro Nishi",
		Cover:  "https://picsum.photos/seed/embercrown/300/420",
		Genre:  []string{"Fantasy", "Romance", "Political"},
		Status: "Ongoing",
		Rating: 4.5,
		Views:  "3.2M",
		Description: "A commoner girl is accidentally crowned queen of a dying kingdom and must navigate court intrigue, scheming nobles, and an unexpected romance with the exiled prince who wants his throne back.",
		Chapters: []Chapter{
			{
				ID: "ch1", Number: 1, Title: "The Wrong Crown",
				Translations: []Translation{
					{ID: "official-en", Label: "English (Official)", Author: "Square Enix", Type: "official", Pages: mockPages("embercrown", "ch1", 20)},
					{ID: "fan-en", Label: "English (Fan — RoyalScans)", Author: "RoyalScans", Type: "fan", Pages: mockPages("embercrown", "ch1", 20)},
				},
			},
		},
	},
	{
		ID:     "salt-tide",
		Title:  "Salt & Tide",
		Author: "Mao Ishikawa",
		Artist: "Mao Ishikawa",
		Cover:  "https://picsum.photos/seed/salttide/300/420",
		Genre:  []string{"Slice of Life", "Drama", "Coming of Age"},
		Status: "Completed",
		Rating: 4.7,
		Views:  "900K",
		Description: "A quiet story about a fisherman's daughter spending her last summer in her seaside hometown before leaving for the city. About family, the ocean, and the things we carry with us.",
		Chapters: []Chapter{
			{
				ID: "ch1", Number: 1, Title: "Last Summer",
				Translations: []Translation{
					{ID: "official-en", Label: "English (Official)", Author: "Manga UP!", Type: "official", Pages: mockPages("salttide", "ch1", 14)},
					{ID: "fan-en", Label: "English (Fan — TideScans)", Author: "TideScans", Type: "fan", Pages: mockPages("salttide", "ch1", 14)},
				},
			},
		},
	},
	{
		ID:     "zero-protocol",
		Title:  "Zero Protocol",
		Author: "Daisuke Kato",
		Artist: "Yuna Abe",
		Cover:  "https://picsum.photos/seed/zeroprotocol/300/420",
		Genre:  []string{"Action", "Military", "Sci-Fi"},
		Status: "Ongoing",
		Rating: 4.4,
		Views:  "1.1M",
		Description: "An elite black ops team discovers their most dangerous mission was designed to kill them. Now they fight through a conspiracy that goes all the way to the top.",
		Chapters: []Chapter{
			{
				ID: "ch1", Number: 1, Title: "Black Site",
				Translations: []Translation{
					{ID: "official-en", Label: "English (Official)", Author: "Viz Media", Type: "official", Pages: mockPages("zeroprotocol", "ch1", 19)},
					{ID: "fan-en", Label: "English (Fan — ZeroScans)", Author: "ZeroScans", Type: "fan", Pages: mockPages("zeroprotocol", "ch1", 19)},
				},
			},
		},
	},
}

func mockPages(mangaID, chapterID string, count int) []string {
	pages := make([]string, count)
	for i := 0; i < count; i++ {
		seed := mangaID + chapterID + string(rune('a'+i))
		pages[i] = "https://picsum.photos/seed/" + seed + "/800/1200"
	}
	return pages
}

func GetManga(id string) *Manga {
	for i := range Catalog {
		if Catalog[i].ID == id {
			return &Catalog[i]
		}
	}
	return nil
}

func GetChapter(manga *Manga, chapterID string) *Chapter {
	for i := range manga.Chapters {
		if manga.Chapters[i].ID == chapterID {
			return &manga.Chapters[i]
		}
	}
	return nil
}

func GetTranslation(chapter *Chapter, translationID string) *Translation {
	for i := range chapter.Translations {
		if chapter.Translations[i].ID == translationID {
			return &chapter.Translations[i]
		}
	}
	if len(chapter.Translations) > 0 {
		return &chapter.Translations[0]
	}
	return nil
}
