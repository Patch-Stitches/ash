package theme

import "github.com/charmbracelet/lipgloss"

// Theme represents a complete color scheme
type Theme struct {
	Name          string
	Primary       lipgloss.Color
	Secondary     lipgloss.Color
	Accent        lipgloss.Color
	Text          lipgloss.Color
	DimText       lipgloss.Color
	Background    lipgloss.Color
	Border        lipgloss.Color
	RowHighlight  lipgloss.Color
	ColHighlight  lipgloss.Color
	CellHighlight lipgloss.Color
	SearchMatch   lipgloss.Color
	Success       lipgloss.Color
	Error         lipgloss.Color
	Warning       lipgloss.Color
}

var (
	// Available themes inspired by modern design systems
	themes = map[string]Theme{
		"crimson": {
			Name:          "Crimson Sheets",
			Primary:       lipgloss.Color("#d45b5b"),
			Secondary:     lipgloss.Color("#000000"),
			Accent:        lipgloss.Color("#d9ad66"),
			Text:          lipgloss.Color("#d45b5b"),
			DimText:       lipgloss.Color("#6a3f3f"),
			Background:    lipgloss.Color("#171313"),
			Border:        lipgloss.Color("#d45b5b"),
			RowHighlight:  lipgloss.Color("#514040"),
			ColHighlight:  lipgloss.Color("#b36c6c"),
			CellHighlight: lipgloss.Color("#d45b5b"),
			SearchMatch:   lipgloss.Color("#d45b5b"),
			Success:       lipgloss.Color("#ffba08"),
			Error:         lipgloss.Color("#d45b5b"),
			Warning:       lipgloss.Color("#514040"),
		},
		"sand": {
			Name:          "Red Sand",
			Primary:       lipgloss.Color("#d7a94d"),
			Secondary:     lipgloss.Color("#000000"),
			Accent:        lipgloss.Color("#FFE1A8"),
			Text:          lipgloss.Color("#d7a94d"),
			DimText:       lipgloss.Color("#91896a"),
			Background:    lipgloss.Color("#2a2720"),
			Border:        lipgloss.Color("#d7a94d"),
			RowHighlight:  lipgloss.Color("#454138"),
			ColHighlight:  lipgloss.Color("#a48953"),
			CellHighlight: lipgloss.Color("#d7a94d"),
			SearchMatch:   lipgloss.Color("#d7a94d"),
			Success:       lipgloss.Color("#C9CBA3"),
			Error:         lipgloss.Color("#723D46"),
			Warning:       lipgloss.Color("#bf7368"),
		},
		"purple": {
			Name:          "Purple Mist",
			Primary:       lipgloss.Color("#aa7bc7"),
			Secondary:     lipgloss.Color("#000000"),
			Accent:        lipgloss.Color("#d9ad66"),
			Text:          lipgloss.Color("#aa7bc7"),
			DimText:       lipgloss.Color("#664d75"),
			Background:    lipgloss.Color("#28202a"),
			Border:        lipgloss.Color("#aa7bc7"),
			RowHighlight:  lipgloss.Color("#372c3e"),
			ColHighlight:  lipgloss.Color("#8f6ea2"),
			CellHighlight: lipgloss.Color("#aa7bc7"),
			SearchMatch:   lipgloss.Color("#aa7bc7"),
			Success:       lipgloss.Color("#d6b05c"),
			Error:         lipgloss.Color("#c77171"),
			Warning:       lipgloss.Color("#514040"),
		},
		"eldritch": {
			Name:          "Eldritch Tomes",
			Primary:       lipgloss.Color("#66c698"),
			Secondary:     lipgloss.Color("#000000"),
			Accent:        lipgloss.Color("#a48cf2"),
			Text:          lipgloss.Color("#66c698"),
			DimText:       lipgloss.Color("#46543d"),
			Background:    lipgloss.Color("#252a20"),
			Border:        lipgloss.Color("#66c698"),
			RowHighlight:  lipgloss.Color("#484f41"),
			ColHighlight:  lipgloss.Color("#6b9a83"),
			CellHighlight: lipgloss.Color("#66c698"),
			SearchMatch:   lipgloss.Color("#66c698"),
			Success:       lipgloss.Color("#74b294"),
			Error:         lipgloss.Color("#c3686e"),
			Warning:       lipgloss.Color("#deb478"),
		},
		"gruvbox": {
			Name:          "Gruvbox Dark",
			Primary:       lipgloss.Color("#D3869B"),
			Secondary:     lipgloss.Color("#83A598"),
			Accent:        lipgloss.Color("#B8BB26"),
			Text:          lipgloss.Color("#EBDBB2"),
			DimText:       lipgloss.Color("#928374"),
			Background:    lipgloss.Color("#282828"),
			Border:        lipgloss.Color("#3C3836"),
			RowHighlight:  lipgloss.Color("#1D2021"),
			ColHighlight:  lipgloss.Color("#3C3836"),
			CellHighlight: lipgloss.Color("#FABD2F"),
			SearchMatch:   lipgloss.Color("#FE8019"),
			Success:       lipgloss.Color("#B8BB26"),
			Error:         lipgloss.Color("#FB4934"),
			Warning:       lipgloss.Color("#FABD2F"),
		},
		"dracula": {
			Name:          "Dracula",
			Primary:       lipgloss.Color("#BD93F9"),
			Secondary:     lipgloss.Color("#8BE9FD"),
			Accent:        lipgloss.Color("#50FA7B"),
			Text:          lipgloss.Color("#F8F8F2"),
			DimText:       lipgloss.Color("#6272A4"),
			Background:    lipgloss.Color("#282A36"),
			Border:        lipgloss.Color("#44475A"),
			RowHighlight:  lipgloss.Color("#21222C"),
			ColHighlight:  lipgloss.Color("#44475A"),
			CellHighlight: lipgloss.Color("#FFB86C"),
			SearchMatch:   lipgloss.Color("#F1FA8C"),
			Success:       lipgloss.Color("#50FA7B"),
			Error:         lipgloss.Color("#FF5555"),
			Warning:       lipgloss.Color("#FFB86C"),
		},
		// Light themes
		"catppuccin-latte": {
			Name:          "Catppuccin Latte",
			Primary:       lipgloss.Color("#8839EF"),
			Secondary:     lipgloss.Color("#04A5E5"),
			Accent:        lipgloss.Color("#40A02B"),
			Text:          lipgloss.Color("#4C4F69"),
			DimText:       lipgloss.Color("#9CA0B0"),
			Background:    lipgloss.Color("#EFF1F5"),
			Border:        lipgloss.Color("#DCE0E8"),
			RowHighlight:  lipgloss.Color("#E6E9EF"),
			ColHighlight:  lipgloss.Color("#DCE0E8"),
			CellHighlight: lipgloss.Color("#7287FD"),
			SearchMatch:   lipgloss.Color("#DF8E1D"),
			Success:       lipgloss.Color("#40A02B"),
			Error:         lipgloss.Color("#D20F39"),
			Warning:       lipgloss.Color("#FE640B"),
		},
		"solarized-light": {
			Name:          "Solarized Light",
			Primary:       lipgloss.Color("#268BD2"),
			Secondary:     lipgloss.Color("#2AA198"),
			Accent:        lipgloss.Color("#859900"),
			Text:          lipgloss.Color("#657B83"),
			DimText:       lipgloss.Color("#93A1A1"),
			Background:    lipgloss.Color("#FDF6E3"),
			Border:        lipgloss.Color("#EEE8D5"),
			RowHighlight:  lipgloss.Color("#EEE8D5"),
			ColHighlight:  lipgloss.Color("#EEE8D5"),
			CellHighlight: lipgloss.Color("#268BD2"),
			SearchMatch:   lipgloss.Color("#B58900"),
			Success:       lipgloss.Color("#859900"),
			Error:         lipgloss.Color("#DC322F"),
			Warning:       lipgloss.Color("#CB4B16"),
		},
		"github-light": {
			Name:          "GitHub Light",
			Primary:       lipgloss.Color("#0969DA"),
			Secondary:     lipgloss.Color("#8250DF"),
			Accent:        lipgloss.Color("#1A7F37"),
			Text:          lipgloss.Color("#1F2328"),
			DimText:       lipgloss.Color("#656D76"),
			Background:    lipgloss.Color("#FFFFFF"),
			Border:        lipgloss.Color("#D0D7DE"),
			RowHighlight:  lipgloss.Color("#F6F8FA"),
			ColHighlight:  lipgloss.Color("#EAEEF2"),
			CellHighlight: lipgloss.Color("#0969DA"),
			SearchMatch:   lipgloss.Color("#9A6700"),
			Success:       lipgloss.Color("#1A7F37"),
			Error:         lipgloss.Color("#CF222E"),
			Warning:       lipgloss.Color("#9A6700"),
		},
		"one-light": {
			Name:          "One Light",
			Primary:       lipgloss.Color("#A626A4"),
			Secondary:     lipgloss.Color("#0184BC"),
			Accent:        lipgloss.Color("#50A14F"),
			Text:          lipgloss.Color("#383A42"),
			DimText:       lipgloss.Color("#A0A1A7"),
			Background:    lipgloss.Color("#FAFAFA"),
			Border:        lipgloss.Color("#DBDBDC"),
			RowHighlight:  lipgloss.Color("#F0F0F0"),
			ColHighlight:  lipgloss.Color("#E5E5E6"),
			CellHighlight: lipgloss.Color("#4078F2"),
			SearchMatch:   lipgloss.Color("#C18401"),
			Success:       lipgloss.Color("#50A14F"),
			Error:         lipgloss.Color("#E45649"),
			Warning:       lipgloss.Color("#C18401"),
		},
	}

	// currentTheme is the active theme
	currentTheme = themes["crimson"]
)

// GetThemeNames returns all available theme names
func GetThemeNames() []string {
	return []string{"crimson", "sand", "purple", "eldritch", "gruvbox", "dracula", "RedSand", "solarized-light", "github-light", "one-light"}
}

// SetTheme changes the current theme
func SetTheme(name string) bool {
	if t, ok := themes[name]; ok {
		currentTheme = t
		return true
	}
	return false
}

// GetCurrentTheme returns the current active theme
func GetCurrentTheme() Theme {
	return currentTheme
}
