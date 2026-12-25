package content

import (
	"time"
	_ "time/tzdata"
)

var loveLocation = mustLoadLocation("America/Santiago")

func mustLoadLocation(name string) *time.Location {
	loc, err := time.LoadLocation(name)
	if err != nil {
		panic(err)
	}
	return loc
}

type Site struct {
	Meta         Meta
	Relationship Relationship
	Letter       Letter
	Profile      Profile
	Song         Song
}

type Relationship struct {
	Since    time.Time
	Location *time.Location
}

type Meta struct {
	Title      string
	ThemeColor string
}

type Letter struct {
	Kicker   string
	Epigraph []string
	Body     []string
	AgeLabel string
	AgeSub   string
}

type Profile struct {
	Index     string
	Name      string
	Avatar    string
	AvatarAlt string
	Likes     []Like
}

type Like struct {
	Label string
	Value string
}

type Song struct {
	Kicker      string
	Title       string
	Help        string
	Cover       string
	CoverAlt    string
	EmbedURL    string
	IFrameTitle string
}

func SiteContent() Site {
	return Site{
		Meta: Meta{
			Title:      "Para Alice",
			ThemeColor: "#f7fbfe",
		},
		Relationship: Relationship{
			Since:    time.Date(2026, time.August, 27, 0, 0, 0, 0, loveLocation),
			Location: loveLocation,
		},
		Letter: Letter{
			Kicker: "[01] > para alice, mi esposa_",
			Epigraph: []string{
				"me encanta.",
				"me encanta encontrar tranquilidad y olvidarme de todo cuando estoy junto a ti, porque solamente puedo pensar en vos.",
				"me encanta las cosas que dices, la forma en que me hablas, tus palabras y tus ocurrencias.",
				"me encanta tenerte en mi vida, poder coincidir contigo y descubrir, cada dia, que hay muchisimas razones por las que me enamoro mas de vos.",
			},
			Body: []string{
				"gracias por estar conmigo durante este año, por todo el cariño que me das y por hacerme sentir querido.",
				"no sabes lo feliz que me hace tenerte en mi vida. yo te amo muchisimo.",
			},
			AgeLabel: "Hace",
			AgeSub:   "que somos pololos.",
		},
		Profile: Profile{
			Index:     "[02]",
			Name:      "ALICE",
			Avatar:    "/assets/moox_icon.png",
			AvatarAlt: "Icono de Alice",
			Likes: []Like{
				{Label: "LUGAR FAVORITO", Value: "la playa"},
				{Label: "COMIDA", Value: "sushi, pastel de choclo"},
				{Label: "ANIMALES", Value: "gatos, conejos, pandas rojos y ardillas voladoras"},
				{Label: "FLORES", Value: "camelias, peonías, lirios, gerberas, tulipanes y dalias"},
			},
		},
		Song: Song{
			Kicker:      "[03] nuestra canción",
			Title:       "Tú y Yo - Original",
			Help:        "toca para escuchar",
			Cover:       "/assets/cover.jpg",
			CoverAlt:    "Portada de Tú y Yo - Original",
			EmbedURL:    "https://open.spotify.com/embed/track/2WvSzsDOhSpZSqRdHwFAQD?utm_source=generator",
			IFrameTitle: "Tú y Yo - Original en Spotify",
		},
	}
}
