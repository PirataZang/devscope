package ui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/devscope/devscope/internal/core"
)

// Ilustrações em pixel e degradês.
//
// Cada letra do mapa é um pixel; duas linhas de pixels viram uma linha de "▀"
// na tela, então 16×12 pixels ocupam 16 colunas por 6 linhas. "." é
// transparente. As tintas são papéis do tema, nunca hex: o ícone acompanha os
// quinze temas sem redesenho. Ver docs/DESIGN.md §7.1.

const (
	pixelArtW = 16
	pixelArtH = 6
)

type pixelArt [12]string

var tabArts = map[Tab]pixelArt{
	TabOverview: {
		"aaaaaaaaaaaaaaaa",
		"adddddddddddddda",
		"adddddddddddysda",
		"adddddddddddysda",
		"adddddddsdddysda",
		"addddysdsdddysda",
		"addsdysdsdsdysda",
		"adddddddddddddda",
		"aaaaaaaaaaaaaaaa",
		"......bbbb......",
		"....bbbbbbbb....",
		"................",
	},
	TabGit: {
		"......llll......",
		".....laaaal.....",
		".....laaaal.....",
		"...bblaaaalbb...",
		"..bb..llll..bb..",
		"..b..........b..",
		"..b..........b..",
		".llll......llll.",
		"laaaal....laaaal",
		"laaaalbbbblaaaal",
		"laaaalbbbblaaaal",
		".llll......llll.",
	},
	TabWorktrees: {
		"......ssss......",
		"....ssssssss....",
		"...sslssssssss..",
		"..ssssssslsssss.",
		"..sslssssssssss.",
		"...sssssssslss..",
		"....sssbbsss....",
		"..b....bb...b...",
		"...bb..bb.bb....",
		".....bbbbb......",
		".......bb.......",
		"....aaaaaaaa....",
	},
	TabReleases: {
		".......ww.......",
		"......wwww......",
		"......waaw......",
		".....waaaaw.....",
		".....waddaw.....",
		".....waddaw.....",
		".....waaaaw.....",
		"....bwaaaawb....",
		"...bbwaaaawbb...",
		"...bb.yyyy.bb...",
		"......ryyr......",
		".......rr.......",
	},
	TabActions: {
		".....aaaaaa.....",
		"...aabbbbbbaa...",
		"..abbbbbbbbbba..",
		".abbbwwbbbbbbba.",
		".abbbwwwwbbbbba.",
		"abbbbwwwwwwbbbba",
		"abbbbwwwwwwbbbba",
		".abbbwwwwbbbbba.",
		".abbbwwbbbbbbba.",
		"..abbbbbbbbbba..",
		"...aabbbbbbaa...",
		".....aaaaaa.....",
	},
	TabJenkins: {
		"......aaaa......",
		"..aa..aaaa..aa..",
		"..aaaaaaaaaaaa..",
		"...aaabbbbaaa...",
		"aaaaab....baaaaa",
		"aaaab......baaaa",
		"aaaab......baaaa",
		"aaaaab....baaaaa",
		"...aaabbbbaaa...",
		"..aaaaaaaaaaaa..",
		"..aa..aaaa..aa..",
		"......aaaa......",
	},
	TabTasks: {
		"..aaaallllaaaa..",
		"..adddddddddda..",
		"..adsdddddddda..",
		"..adsdmmmmmmda..",
		"..adddddddddda..",
		"..adsdddddddda..",
		"..adsdmmmmddda..",
		"..adddddddddda..",
		"..adydddddddda..",
		"..adydmmmmmdda..",
		"..adddddddddda..",
		"..aaaaaaaaaaaa..",
	},
	TabContainers: {
		"......lll.......",
		"......lbl.......",
		"..lll.lll.lll...",
		"..lbl.lbl.lbl...",
		"..lll.lll.lll...",
		"aaaaaaaaaaaaa.aa",
		"aaaaaaaaaaaaaaa.",
		"aawaaaaaaaaaaa..",
		".aaaaaaaaaaaa...",
		"..aaaaaaaaaa....",
		"....aaaaaa......",
		"................",
	},
	TabSwarm: {
		"......aaaa......",
		".....abbbba.....",
		".....abbbba.....",
		"......aaaa......",
		"..aaaa....aaaa..",
		".abbbba..abbbba.",
		".abbbba..abbbba.",
		"..aaaa....aaaa..",
		"......aaaa......",
		".....abbbba.....",
		".....abbbba.....",
		"......aaaa......",
	},
	TabKubernetes: {
		".......aa.......",
		"..a...aaaa...a..",
		"...aaabbbbaaa...",
		"...aab.ll.baa...",
		"...ab..ll..ba...",
		"aaab.llwwll.baaa",
		"aaab.llwwll.baaa",
		"...ab..ll..ba...",
		"...aab.ll.baa...",
		"...aaabbbbaaa...",
		"..a...aaaa...a..",
		".......aa.......",
	},
	TabNginx: {
		"..aaaaaaaaaaaa..",
		"..adddddddddda..",
		"..adsdyddmmmda..",
		"..adddddddddda..",
		"..aaaaaaaaaaaa..",
		"..adddddddddda..",
		"..adsdsddmmmda..",
		"..adddddddddda..",
		"..aaaaaaaaaaaa..",
		"..adsdyddmmmda..",
		"..aaaaaaaaaaaa..",
		"................",
	},
	TabCloudflare: {
		"......llll......",
		"....llaaaall....",
		"...laaaaaaaal...",
		"..laaaaaaaaaall.",
		".laaaaaaaaaaaaal",
		"laaaaaaaaaaaaaal",
		"laaaaaaaaaaaaaal",
		".bbbbbbbbbbbbbb.",
		"................",
		"...y...y...y....",
		"..y...y...y.....",
		"................",
	},
	TabNgrok: {
		".....aaaaaa.....",
		"...aabbbbbbaa...",
		"..abbddddddbba..",
		".abbddddddddbba.",
		".abddddddddddba.",
		"abdddddwwdddddba",
		"abddddddddddddba",
		"abdddddwwdddddba",
		"abddddwwwwddddba",
		"abddddddddddddba",
		"abdddwwwwwwdddba",
		"................",
	},
	TabCFTunnel: {
		"......llll......",
		"....llaaaall....",
		"..llaaaaaaaall..",
		".laaaaaaaaaaaal.",
		".bbbbbbbbbbbbbb.",
		".......ww.......",
		"......wwww......",
		".......ww.......",
		".......ww.......",
		"...mmmmmmmmmm...",
		"...mdsddddddm...",
		"...mmmmmmmmmm...",
	},
	TabAPI: {
		"..aaa......aaa..",
		"..a....yy....a..",
		"..a...yy.....a..",
		"..a..yyy.....a..",
		".aa..yyyyy...aa.",
		"aa.....yyy....aa",
		"aa....yyy.....aa",
		".aa...yy.....aa.",
		"..a..yy......a..",
		"..a..y.......a..",
		"..a..........a..",
		"..aaa......aaa..",
	},
	TabDatabase: {
		"...llllllllll...",
		".llaaaaaaaaaall.",
		".llllllllllllll.",
		".abbbbbbbbbbbba.",
		".abbbbbbbbbsbba.",
		".llllllllllllll.",
		".abbbbbbbbbbbba.",
		".abbbbbbbbbsbba.",
		".llllllllllllll.",
		".abbbbbbbbbsbba.",
		".aabbbbbbbbbbaa.",
		"...aaaaaaaaaa...",
	},
	TabJSON: {
		"..aaa......aaa..",
		"..a..........a..",
		"..a..........a..",
		"..a..........a..",
		".aa..........aa.",
		"aa..ww.ww.ww..aa",
		"aa..ww.ww.ww..aa",
		".aa..........aa.",
		"..a..........a..",
		"..a..........a..",
		"..a..........a..",
		"..aaa......aaa..",
	},
	TabJWT: {
		".....mmmmmm.....",
		"....mm....mm....",
		"....mm....mm....",
		"....mm....mm....",
		"..aaaaaaaaaaaa..",
		"..allllllllllb..",
		"..aaaaaddaaaab..",
		"..aaaaddddaaab..",
		"..aaaaaddaaaab..",
		"..aaaaaddaaaab..",
		"..aaaaaaaaaaab..",
		"..bbbbbbbbbbbb..",
	},
	TabLogs: {
		"mmmmmmmmmmmmmmmm",
		"mrmymsmmmmmmmmmm",
		"mddddddddddddddm",
		"mdsddddddddddddm",
		"mddsdddddddddddm",
		"mdddsddddddddddm",
		"mddsdddddddddddm",
		"mdsddwwwwddddddm",
		"mddddddddddddddm",
		"mddddddddddddddm",
		"mmmmmmmmmmmmmmmm",
		"................",
	},
}

// inkFor traduz a letra do mapa na cor do tema. `accent` é a cor do módulo.
func inkFor(c byte, accent lipgloss.Color) (lipgloss.Color, bool) {
	switch c {
	case 'a':
		return accent, true
	case 'b':
		return mixColor(accent, ColorBg, .5), true
	case 'l':
		return mixColor(accent, ColorText, .45), true
	case 'w':
		return ColorText, true
	case 'd':
		return ColorBgPanel, true
	case 'm':
		return ColorMuted, true
	case 's':
		return ColorSuccess, true
	case 'y':
		return ColorWarning, true
	case 'r':
		return ColorDanger, true
	}
	return "", false
}

// renderPixels junta duas linhas de pixels em cada linha de texto.
func renderPixels(rows []string, ink func(c byte, x int) (lipgloss.Color, bool)) []string {
	out := make([]string, 0, (len(rows)+1)/2)
	for y := 0; y < len(rows); y += 2 {
		var b strings.Builder
		for x := 0; x < len(rows[y]); x++ {
			top, hasTop := ink(rows[y][x], x)
			var bot lipgloss.Color
			hasBot := false
			if y+1 < len(rows) {
				bot, hasBot = ink(rows[y+1][x], x)
			}
			switch {
			case hasTop && hasBot && top == bot:
				b.WriteString(lipgloss.NewStyle().Foreground(top).Render("█"))
			case hasTop && hasBot:
				b.WriteString(lipgloss.NewStyle().Foreground(top).Background(bot).Render("▀"))
			case hasTop:
				b.WriteString(lipgloss.NewStyle().Foreground(top).Render("▀"))
			case hasBot:
				b.WriteString(lipgloss.NewStyle().Foreground(bot).Render("▄"))
			default:
				b.WriteByte(' ')
			}
		}
		out = append(out, b.String())
	}
	return out
}

// tabArt é a ilustração do módulo: pixelArtW × pixelArtH células.
func tabArt(t Tab) []string { return tabArtFrame(t, 0) }

// tabArtFrame é a mesma ilustração em movimento. O quadro 0 é o desenho parado:
// luzes piscam, os nós do Git acendem em sequência e a baleia sobe e desce.
func tabArtFrame(t Tab, frame int) []string { return drawTabArt(t, frame, false) }

// tabArtDim é o desenho do módulo que não está aberto: parado e quase sem cor.
func tabArtDim(t Tab) []string { return drawTabArt(t, 0, true) }

func drawTabArt(t Tab, frame int, dim bool) []string {
	art, ok := tabArts[t]
	if !ok {
		art = tabArts[TabLogs]
	}
	rows := art[:]
	if t == TabContainers && frame%16 >= 8 {
		rows = append([]string{strings.Repeat(".", pixelArtW)}, rows[:len(rows)-1]...)
	}
	if frame > 0 {
		moved := make([]string, len(rows))
		for y, row := range rows {
			b := []byte(row)
			for x, c := range b {
				switch {
				case (c == 's' || c == 'y') && (frame/4+x+y)%4 == 0:
					b[x] = 'd'
				case t == TabGit && c == 'a' && frame/6%4 == gitNode(x, y):
					b[x] = 'w'
				}
			}
			moved[y] = string(b)
		}
		rows = moved
	}
	accent := tabAccentColor(t)
	return renderPixels(rows, func(c byte, _ int) (lipgloss.Color, bool) {
		ink, ok := inkFor(c, accent)
		if dim && c != 'd' {
			ink = mixColor(mixColor(ink, ColorMuted, .7), ColorBg, .3)
		}
		return ink, ok
	})
}

// gitNode numera os três nós do desenho do Git no sentido do merge: esquerda,
// o de cima (a branch) e direita.
func gitNode(x, y int) int {
	switch {
	case y < 7:
		return 1
	case x < pixelArtW/2:
		return 0
	}
	return 2
}

// pixelFont: letras de 5 linhas para o logo e para o emblema da stack.
var pixelFont = map[rune][5]string{
	'A': {"0110", "1001", "1111", "1001", "1001"},
	'B': {"1110", "1001", "1110", "1001", "1110"},
	'C': {"0111", "1000", "1000", "1000", "0111"},
	'D': {"1110", "1001", "1001", "1001", "1110"},
	'E': {"1111", "1000", "1110", "1000", "1111"},
	'F': {"1111", "1000", "1110", "1000", "1000"},
	'G': {"0111", "1000", "1011", "1001", "0111"},
	'H': {"1001", "1001", "1111", "1001", "1001"},
	'I': {"111", "010", "010", "010", "111"},
	'J': {"0011", "0001", "0001", "1001", "0110"},
	'K': {"1001", "1010", "1100", "1010", "1001"},
	'L': {"1000", "1000", "1000", "1000", "1111"},
	'M': {"10001", "11011", "10101", "10001", "10001"},
	'N': {"1001", "1101", "1011", "1001", "1001"},
	'O': {"0110", "1001", "1001", "1001", "0110"},
	'P': {"1110", "1001", "1110", "1000", "1000"},
	'Q': {"0110", "1001", "1001", "1011", "0111"},
	'R': {"1110", "1001", "1110", "1010", "1001"},
	'S': {"0111", "1000", "0110", "0001", "1110"},
	'T': {"11111", "00100", "00100", "00100", "00100"},
	'U': {"1001", "1001", "1001", "1001", "0110"},
	'V': {"10001", "10001", "10001", "01010", "00100"},
	'W': {"10001", "10001", "10101", "11011", "10001"},
	'X': {"1001", "1001", "0110", "1001", "1001"},
	'Y': {"10001", "01010", "00100", "00100", "00100"},
	'Z': {"1111", "0001", "0110", "1000", "1111"},
}

// pixelText monta o texto em 5 linhas de pixels, uma coluna entre as letras.
func pixelText(s string) []string {
	rows := make([]string, 5)
	for _, r := range s {
		g, ok := pixelFont[r]
		if !ok {
			continue
		}
		for i := range rows {
			if rows[i] != "" {
				rows[i] += "0"
			}
			rows[i] += g[i]
		}
	}
	return rows
}

// renderLogo é o DEVSCOPE em pixel, com degradê: 3 linhas.
func renderLogo() []string {
	rows := pixelText("DEVSCOPE")
	w := len(rows[0])
	return renderPixels(rows, func(c byte, x int) (lipgloss.Color, bool) {
		return mixColor(ColorPrimary, ColorAccent, float64(x)/float64(w-1)), c == '1'
	})
}

// stackBadge é o emblema da stack principal: a sigla em pixel sobre a cor dela.
func stackBadge(p core.Project) []string {
	fws := projectFrameworks(p)
	name, color := "", ColorMuted
	if len(fws) > 0 {
		name, color = fws[0].Name, stackColor(fws[0].Name)
	}
	text := pixelText(stackInitials(name))
	left := (pixelArtW - len(text[0])) / 2
	rows := make([]string, 12)
	for y := range rows {
		line := strings.Repeat("0", pixelArtW)
		if i := y - 4; i >= 0 && i < len(text) && left > 0 {
			line = strings.Repeat("0", left) + text[i] + strings.Repeat("0", pixelArtW-left-len(text[i]))
		}
		if y == 0 || y == len(rows)-1 { // cantos arredondados
			line = "." + line[1:pixelArtW-1] + "."
		}
		rows[y] = line
	}
	return renderPixels(rows, func(c byte, _ int) (lipgloss.Color, bool) {
		if c == '1' {
			return ColorBg, true
		}
		return color, c == '0'
	})
}

// stackInitials: até três letras que a fonte sabe desenhar.
func stackInitials(name string) string {
	switch strings.ToLower(name) {
	case "node.js":
		return "JS"
	case "php":
		return "PHP"
	case "python":
		return "PY"
	case "rust":
		return "RS"
	case "maven", "gradle":
		return "JVM"
	case "":
		return "DEV"
	}
	out := ""
	for _, r := range strings.ToUpper(name) {
		if _, ok := pixelFont[r]; ok && len(out) < 3 {
			out += string(r)
		}
	}
	return out
}

// ─── cor ────────────────────────────────────────────────────────────────────

// mixColor caminha de `a` para `b` (0 a 1). Cor que não é hex fica como está.
func mixColor(a, b lipgloss.Color, t float64) lipgloss.Color {
	x, y := hexRGB(string(a)), hexRGB(string(b))
	if x == nil || y == nil {
		return a
	}
	m := func(i int) int { return int(float64(x[i]) + (float64(y[i])-float64(x[i]))*t + .5) }
	return lipgloss.Color(fmt.Sprintf("#%02X%02X%02X", m(0), m(1), m(2)))
}

// gradient pinta o texto de uma cor à outra, em passos de quatro colunas:
// célula a célula o escape custaria mais que a borda.
func gradient(s string, from, to lipgloss.Color) string {
	const step = 4
	r := []rune(s)
	var b strings.Builder
	for i := 0; i < len(r); i += step {
		c := mixColor(from, to, float64(i)/float64(maxInt(1, len(r)-1)))
		b.WriteString(lipgloss.NewStyle().Foreground(c).Render(string(r[i:minInt(i+step, len(r))])))
	}
	return b.String()
}

// pill é o rótulo cheio: texto na cor do fundo sobre a cor dada.
func pill(text string, color lipgloss.Color) string {
	return lipgloss.NewStyle().Foreground(ColorBg).Background(color).Bold(true).Render(" " + text + " ")
}

// tabLabel é uma aba da régua numerada; a ativa vira pílula na cor do módulo.
// Não muda a largura do rótulo, que já vem com um espaço de cada lado.
func (a *App) tabLabel(label string, active bool) string {
	if !active {
		return StyleMuted.Render(label)
	}
	return lipgloss.NewStyle().Foreground(ColorBg).Background(tabAccentColor(a.tab)).Bold(true).Render(label)
}

// onPanel repõe o fundo das barras depois de cada reset. Sem isso o fundo some
// onde houver texto estilizado e a barra sai em retalhos.
func onPanel(s string) string { return onColor(s, ColorBgPanel) }

func onColor(s string, bg lipgloss.Color) string {
	mark, _, _ := strings.Cut(lipgloss.NewStyle().Background(bg).Render("x"), "x")
	if mark == "" { // terminal sem cor
		return s
	}
	return mark + strings.ReplaceAll(s, "\x1b[0m", "\x1b[0m"+mark) + "\x1b[0m"
}

// commandBar é a barra de comandos: largura cheia, uma ou mais linhas.
func commandBar(width int, content string) string {
	lines := strings.Split(content, "\n")
	for i, l := range lines {
		lines[i] = onPanel(padRightVisible(" "+truncateVisible(l, maxInt(1, width-2)), width))
	}
	return strings.Join(lines, "\n")
}
