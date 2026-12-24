package render

// Layout and behaviour model of the Sigma Auto Shutdown window.
// All coordinates are client-area pixels of a 630x425 window and were
// measured from the original program's screenshots.

const (
	Width  = 630
	Height = 425
)

const (
	KindGold = iota
	KindRed
	KindPower
	KindIcon
)

const (
	ActSchedule = iota
	ActAbort
	ActForce
	ActOpenLink
)

type Button struct {
	Label   string
	Tip     string
	X, Y    int
	W, H    int
	Kind    int
	Seconds uint32
	Action  int
	Asset   string
	URL     string
}

var Buttons = []Button{
	{Label: "1 Minute", Tip: "إغلاق الجهاز بعد دقيقة واحدة", X: 32, Y: 94, W: 141, H: 41, Kind: KindGold, Seconds: 60, Action: ActSchedule},
	{Label: "2 Minutes", Tip: "إغلاق الجهاز بعد دقيقتين", X: 32, Y: 174, W: 141, H: 41, Kind: KindGold, Seconds: 120, Action: ActSchedule},
	{Label: "5 Minutes", Tip: "إغلاق الجهاز بعد 5 دقائق", X: 32, Y: 248, W: 141, H: 41, Kind: KindGold, Seconds: 300, Action: ActSchedule},
	{Label: "10 Minutes", Tip: "إغلاق الجهاز بعد 10 دقائق", X: 32, Y: 324, W: 141, H: 41, Kind: KindGold, Seconds: 600, Action: ActSchedule},
	{Label: "15 Minutes", Tip: "إغلاق الجهاز بعد 15 دقيقة", X: 235, Y: 175, W: 146, H: 41, Kind: KindGold, Seconds: 900, Action: ActSchedule},
	{Label: "30 Minutes", Tip: "إغلاق الجهاز بعد 30 دقيقة", X: 235, Y: 250, W: 146, H: 41, Kind: KindGold, Seconds: 1800, Action: ActSchedule},
	{Label: "1 Hour", Tip: "إغلاق الجهاز بعد ساعة واحدة", X: 448, Y: 98, W: 146, H: 41, Kind: KindGold, Seconds: 3600, Action: ActSchedule},
	{Label: "2 Hours", Tip: "إغلاق الجهاز بعد ساعتين", X: 448, Y: 175, W: 146, H: 41, Kind: KindGold, Seconds: 7200, Action: ActSchedule},
	{Label: "5 Hours", Tip: "إغلاق الجهاز بعد 5 ساعات", X: 448, Y: 250, W: 146, H: 41, Kind: KindGold, Seconds: 18000, Action: ActSchedule},
	{Label: "10 Hours", Tip: "إغلاق الجهاز بعد 10 ساعات", X: 448, Y: 324, W: 146, H: 41, Kind: KindGold, Seconds: 36000, Action: ActSchedule},
	{Label: "Cancel", Tip: "إلغاء العملية", X: 234, Y: 368, W: 148, H: 39, Kind: KindRed, Action: ActAbort},
	{Label: "", Tip: "إغلاق الجهاز فورًا", X: 532, Y: 39, W: 58, H: 28, Kind: KindPower, Action: ActForce},
	{Label: "", Tip: "صفحة الفيسبوك", X: 17, Y: 22, W: 45, H: 45, Kind: KindIcon, Action: ActOpenLink, Asset: "social_facebook_45x45.png", URL: "https://www.facebook.com/sigma4pc/"},
	{Label: "", Tip: "صفحة البرنامج على سيجما", X: 72, Y: 23, W: 44, H: 44, Kind: KindIcon, Action: ActOpenLink, Asset: "social_web_44x44.png", URL: "https://sigma-4pc.com/11639/sigma-auto-shutdown"},
}

// LabelBaseline returns the text baseline used for a button caption.
func (b Button) LabelBaseline() int {
	if b.Kind == KindRed {
		return b.Y + b.H/2 + 9
	}
	return b.Y + b.H/2 + 10
}

// Title drawing parameters.
const (
	TitleX        = 254
	TitleBaseline = 75
)

// Gradient colours of the page background (top, bottom).
var (
	BgTop    = [3]uint8{239, 149, 52}
	BgBottom = [3]uint8{220, 131, 36}
)

// Logo placement.
const (
	LogoX = 171
	LogoY = 17
)
