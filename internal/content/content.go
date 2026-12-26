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
	Meta          Meta
	Nav           []NavItem
	Relationship  Relationship
	Letter        Letter
	Profile       Profile
	Songs         Songs
	DailyMessages DailyMessages
}

type Meta struct {
	Title      string
	ThemeColor string
}

type NavItem struct {
	Key   string
	Label string
	Href  string
}

type Relationship struct {
	Since    time.Time
	Location *time.Location
}

type Letter struct {
	Kicker   string
	Epigraph []string
	Body     []string
	AgeLabel string
	AgeSub   string
}

type Profile struct {
	Index   string
	Choices []ProfileChoice
}

type ProfileChoice struct {
	Name      string
	Avatar    string
	AvatarAlt string
	Likes     []Like
}

type Like struct {
	Label string
	Value string
	Note  string
}

type Songs struct {
	Kicker string
	Help   string
	Items  []Song
}

type Song struct {
	Title       string
	Cover       string
	CoverAlt    string
	EmbedURL    string
	IFrameTitle string
}

type DailyMessages struct {
	Kicker string
	Start  time.Time
	Items  []string
}

// DayNumber returns the Santiago calendar day as a whole number of days since
// the Unix epoch, so date differences are unaffected by timezone offsets or DST.
func (d DailyMessages) DayNumber(t time.Time) int {
	year, month, day := t.In(loveLocation).Date()
	return int(time.Date(year, month, day, 0, 0, 0, 0, time.UTC).Unix() / 86400)
}

func (d DailyMessages) IndexAt(t time.Time) int {
	if len(d.Items) == 0 {
		return 0
	}
	index := (d.DayNumber(t) - d.DayNumber(d.Start)) % len(d.Items)
	if index < 0 {
		index += len(d.Items)
	}
	return index
}

func SiteContent() Site {
	return Site{
		Meta: Meta{
			Title:      "Para Alice",
			ThemeColor: "#f7fbfe",
		},
		Nav: []NavItem{
			{Key: "inicio", Label: "inicio", Href: "/"},
			{Key: "historia", Label: "nuestra historia", Href: "/nuestra-historia"},
			{Key: "mensajes", Label: "mensajes diarios", Href: "/mensajes-diarios"},
			{Key: "recuerdos", Label: "recuerdos", Href: "/recuerdos"},
		},
		Relationship: Relationship{
			Since:    time.Date(2026, time.August, 27, 0, 0, 0, 0, loveLocation),
			Location: loveLocation,
		},
		Letter: Letter{
			Kicker: "[01] > para alice, mi esposa",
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
			Index: "[02]",
			Choices: []ProfileChoice{
				{
					Name:      "🇨🇱 ALICE",
					Avatar:    "/assets/moox_avatar.png",
					AvatarAlt: "Icono de Alice",
					Likes: []Like{
						{
							Label: "LUGAR FAVORITO",
							Value: "la playa",
							Note:  "nos vamos a casar en la playa, yo sé que te encantaría, jiji.",
						},
						{Label: "COMIDA", Value: "sushi, pastel de choclo"},
						{
							Label: "ANIMALES",
							Value: "gatos, conejos, pandas rojos y ardillas voladoras",
						},
						{
							Label: "FLORES",
							Value: "camelias, peonías, lirios, gerberas, tulipanes y dalias",
						},
					},
				},
				{
					Name:      "🇧🇷 JOÃO",
					Avatar:    "/assets/joao_icon.png",
					AvatarAlt: "Icono de Joao",
					Likes: []Like{
						{Label: "LUGAR FAVORITO", Value: "las montañas"},
						{Label: "COMIDA", Value: "arroz con porotos, tapioca y açaí"},
						{
							Label: "ANIMALES",
							Value: "tigre de las nieves, pandas rojos y dachshunds",
						},
						{Label: "FLORES", Value: "peonías, tulipanes, lotos y girasoles"},
					},
				},
			},
		},
		Songs: Songs{
			Kicker: "[03] nuestras canciones",
			Help:   "toca para escuchar",
			Items: []Song{
				{
					Title:       "Tú y Yo - Original",
					Cover:       "/assets/cover.jpg",
					CoverAlt:    "Portada de Tú y Yo - Original",
					EmbedURL:    "https://open.spotify.com/embed/track/2WvSzsDOhSpZSqRdHwFAQD?utm_source=generator",
					IFrameTitle: "Tú y Yo - Original en Spotify",
				},
				{
					Title:       "Lamento Boliviano",
					Cover:       "/assets/lamento-boliviano.jpg",
					CoverAlt:    "Portada de Lamento Boliviano",
					EmbedURL:    "https://open.spotify.com/embed/track/6Pur3hWy6Nzc27ilmsp5HA?utm_source=generator",
					IFrameTitle: "Lamento Boliviano en Spotify",
				},
				{
					Title:       "Es Por Ti",
					Cover:       "/assets/es-por-ti.jpg",
					CoverAlt:    "Portada de Es Por Ti",
					EmbedURL:    "https://open.spotify.com/embed/track/3b1IQflSLrgzYQPGFzI9cl?utm_source=generator",
					IFrameTitle: "Es Por Ti en Spotify",
				},
				{
					Title:       "La Diferencia",
					Cover:       "/assets/la-diferencia.jpg",
					CoverAlt:    "Portada de La Diferencia",
					EmbedURL:    "https://open.spotify.com/embed/track/3kII7smb04nI2T2vnj5eZr?utm_source=generator",
					IFrameTitle: "La Diferencia en Spotify",
				},
				{
					Title:       "Me Enamore",
					Cover:       "/assets/me-enamore.jpg",
					CoverAlt:    "Portada de Me Enamore",
					EmbedURL:    "https://open.spotify.com/embed/track/0MBAAWsk90ti67B9pHhsNE?utm_source=generator",
					IFrameTitle: "Me Enamore en Spotify",
				},
			},
		},
		DailyMessages: DailyMessages{
			Kicker: "mensajes diarios",
			Start:  time.Date(2026, time.December, 26, 0, 0, 0, 0, loveLocation),
			Items: []string{
				`Si hubiéramos sido girasoles, te habría confundido con la mañana. Mientras las demás flores miraban al cielo, yo solo te habría seguido a vos, preguntándome por qué le decían “luz del sol” a lo que en realidad era tu rostro.`,
				`tus ojos son una guerra en la que no me importaria morir`,
			},
		},
	}
}
