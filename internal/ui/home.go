package ui

import (
	"fmt"
	"sort"
	"strconv"
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/devscope/devscope/internal/core"
)

// A tela inicial responde primeiro a "o que precisa de mim agora?".
//
// A lista antiga dava o mesmo peso a todo projeto. Aqui quem tem falha ou
// trabalho pendente vem na frente, desenhado como um terminal em pixel cuja
// tela mostra o estado; o resto são duas listas curtas. Ver docs/DESIGN.md §1.7.

// homeReason é por que o projeto pede atenção e em qual módulo se resolve.
// urgent separa falha de pendência de git: a falha vem antes.
type homeReason struct {
	text   string
	tab    Tab
	urgent bool
}

func projectReason(p core.Project) (homeReason, bool) {
	// Projeto parado tem container "exited" porque alguém o parou: não é falha.
	if p.Status != core.StatusStopped {
		tab := TabTasks
		if p.ContainerCount > 0 || len(p.Containers) > 0 {
			tab = TabContainers
		}
		if probs := overviewProblems(&p); len(probs) > 0 {
			// "loja-api-postgres-1 parado" no cartão da loja-api: o prefixo só
			// empurra o motivo para fora da largura.
			text := strings.TrimPrefix(probs[0], p.Name+"-")
			if len(probs) > 1 {
				text += fmt.Sprintf(" +%d", len(probs)-1)
			}
			return homeReason{text, tab, true}, true
		}
		if p.Status == core.StatusDegraded {
			return homeReason{"projeto degradado", tab, true}, true
		}
	}
	if text := pendingText(p); text != "" {
		return homeReason{text, TabGit, false}, true
	}
	return homeReason{}, false
}

// pendingText é o pendingMarks por extenso: "5 alterações, 3 a enviar".
func pendingText(p core.Project) string {
	c, ahead, behind := projectPending(p)
	var parts []string
	if c == 1 {
		parts = append(parts, "1 alteração")
	} else if c > 1 {
		parts = append(parts, fmt.Sprintf("%d alterações", c))
	}
	if ahead > 0 {
		parts = append(parts, fmt.Sprintf("%d a enviar", ahead))
	}
	if behind > 0 {
		parts = append(parts, fmt.Sprintf("%d a receber", behind))
	}
	return strings.Join(parts, ", ")
}

// homeGroup: 0 falha, 1 pendência, 2 no ar, 3 fora do ar.
func homeGroup(p core.Project) int {
	if r, ok := projectReason(p); ok {
		if r.urgent {
			return 0
		}
		return 1
	}
	if p.Status == core.StatusRunning {
		return 2
	}
	return 3
}

// homeProjects é a lista da tela inicial na ordem em que o cursor anda.
func (a *App) homeProjects() []core.Project {
	projects := filterNestedProjects(sortProjects(a.filteredProjects()))
	sort.SliceStable(projects, func(i, j int) bool {
		return homeGroup(projects[i]) < homeGroup(projects[j])
	})
	a.followHomeCursor(projects)
	return projects
}

// followHomeCursor mantém o cursor no PROJETO, não na posição: a varredura
// reordena a lista sozinha, e o enter não pode abrir outro projeto por isso.
func (a *App) followHomeCursor(projects []core.Project) {
	if a.cursorPath != "" {
		for i := range projects {
			if projects[i].Path == a.cursorPath {
				a.cursor = i
				return
			}
		}
	}
	a.cursor = maxInt(0, minInt(a.cursor, len(projects)-1))
}

func (a *App) resetHomeCursor() { a.cursor, a.cursorPath = 0, "" }

// ─── layout ─────────────────────────────────────────────────────────────────

const (
	homeCardH    = pixelArtH + 4 // moldura + motivo + destino
	homeCardMinW = 36
	homeCardMaxW = 52
	homeSplitW   = 120 // daqui para cima as listas ficam lado a lado
)

// homeLayout reparte a tela. Só depende do tamanho e das contagens, nunca do
// projeto sob o cursor: senão a tela mudaria de forma a cada seta.
type homeLayout struct {
	att, up, n    int // fim da atenção, fim do "no ar", total
	cards, cardW  int
	split         bool
	listH, stripH int
}

func (a *App) homeLayoutFor(projects []core.Project) homeLayout {
	l := homeLayout{n: len(projects)}
	for _, p := range projects {
		switch homeGroup(p) {
		case 0, 1:
			l.att++
			l.up++
		case 2:
			l.up++
		}
	}
	w, h := maxInt(44, a.width), a.height
	if h <= 0 {
		h = 24
	}
	free := h - 3 // topo, contagem e rodapé
	if !a.dashboardCompact() {
		free -= 5 // logo e medidores
	}
	if apps := a.renderAppsStrip(w); apps != "" {
		free -= lipgloss.Height(apps)
	}
	if l.att > 0 && h >= 28 {
		l.cards = minInt(l.att, (w+1)/(homeCardMinW+1))
		l.cardW = minInt(homeCardMaxW, (w+1)/l.cards-1)
		free -= homeCardH + 1
	}
	left, right := l.up-l.cards, l.n-l.up
	l.split = w >= homeSplitW && left > 0 && right > 0
	need := l.n - l.cards + 2
	switch {
	case l.split:
		need = maxInt(left, right) + 2
		if l.att > l.cards {
			need += 2 // títulos dentro do painel da esquerda
		}
	case left > 0 && right > 0:
		need += 3
	}
	if need == 2 && l.cards > 0 {
		need = 0 // tudo virou cartão
	}
	l.listH = maxInt(0, minInt(need, free))
	// O painel do selecionado só entra com o que a lista não usa, e cresce em
	// degraus: fatos, depois containers, depois saúde.
	if spare := free - l.listH; h >= 32 && l.n > 0 {
		if spare < selectedStripHeight && free >= selectedStripHeight+8 {
			l.listH = free - selectedStripHeight
			spare = selectedStripHeight
		}
		if spare >= selectedStripHeight {
			l.stripH = selectedStripHeight
			if h >= 44 && spare >= l.stripH+selectedContainerRows+1 {
				l.stripH += selectedContainerRows + 1
				if h >= 54 && spare >= l.stripH+selectedProbeRows+1 {
					l.stripH += selectedProbeRows + 1
				}
			}
		}
	}
	return l
}

// moveHome é a navegação por setas entre os cartões e as listas.
func (a *App) moveHome(key string, projects []core.Project) {
	if len(projects) == 0 {
		return
	}
	l, c := a.homeLayoutFor(projects), a.cursor
	switch key {
	case "up":
		switch {
		case c < l.cards:
		case l.cards > 0 && (c == l.cards || (l.split && c == l.up)):
			c = 0
		default:
			c--
		}
	case "down":
		if c < l.cards {
			if l.n > l.cards {
				c = l.cards
			}
		} else {
			c++
		}
	case "left":
		switch {
		case c < l.cards:
			c--
		case l.split && c >= l.up:
			c = minInt(l.cards+c-l.up, l.up-1)
		}
	case "right":
		switch {
		case c < l.cards:
			c = minInt(c+1, l.cards-1)
		case l.split && c < l.up:
			c = minInt(l.up+c-l.cards, l.n-1)
		}
	}
	a.cursor = maxInt(0, minInt(c, l.n-1))
	a.cursorPath = projects[a.cursor].Path
}

// ─── cartões ────────────────────────────────────────────────────────────────

func (a *App) renderHomeCards(projects []core.Project, l homeLayout) string {
	title := " " + StyleNormal.Bold(true).Render("PRECISA DE VOCÊ") + StyleMuted.Render(" "+strconv.Itoa(l.att))
	cards := make([]string, 0, 2*l.cards)
	for i := 0; i < l.cards; i++ {
		if i > 0 {
			cards = append(cards, " ")
		}
		cards = append(cards, a.renderHomeCard(projects[i], l.cardW, i == a.cursor))
	}
	return title + "\n" + lipgloss.JoinHorizontal(lipgloss.Top, cards...)
}

func (a *App) renderHomeCard(p core.Project, width int, selected bool) string {
	r, _ := projectReason(p)
	side := []string{
		projectStatusStyle(p.Status).Render(projectStatusWord(p.Status)),
		StyleAccent.Render(projectBranch(p)),
		StyleWarning.Render(pendingMarks(p)),
		StyleMuted.Render(stackName(p)),
	}
	lines := make([]string, 0, homeCardH-2)
	for i, px := range terminalArt(terminalState(p), a.animFrame) {
		row := " " + px
		if i < len(side) {
			row += " " + side[i]
		}
		lines = append(lines, row)
	}
	dest := StyleMuted.Render("→ " + r.tab.String())
	if selected {
		dest = StyleKey.Render("enter") + StyleNormal.Render(" → "+r.tab.String())
	}
	lines = append(lines, " "+StyleNormal.Render(r.text), " "+dest)
	return panelBox(p.Name, lines, width, homeCardH, selected)
}

func projectBranch(p core.Project) string {
	if p.Git != nil && p.Git.IsRepo && p.Git.Branch != "" {
		return p.Git.Branch
	}
	return emDash
}

func stackName(p core.Project) string {
	if fws := projectFrameworks(p); len(fws) > 0 {
		return fws[0].Name
	}
	return ""
}

// ─── listas ─────────────────────────────────────────────────────────────────

type homeSection struct {
	title    string
	from, to int
}

func (a *App) renderHomeLists(projects []core.Project, l homeLayout, width int) string {
	left := []homeSection{{"PRECISA DE VOCÊ", l.cards, l.att}, {"NO AR", maxInt(l.att, l.cards), l.up}}
	right := homeSection{"FORA DO AR", l.up, l.n}
	if !l.split {
		return a.renderHomePanel(projects, append(left, right), width, l.listH)
	}
	lw := width / 2
	return lipgloss.JoinHorizontal(lipgloss.Top,
		a.renderHomePanel(projects, left, lw, l.listH),
		a.renderHomePanel(projects, []homeSection{right}, width-lw, l.listH))
}

// renderHomePanel desenha as seções não vazias num painel só. Com uma seção o
// nome dela é o título da moldura; com mais, cada uma ganha uma linha.
func (a *App) renderHomePanel(projects []core.Project, sections []homeSection, width, height int) string {
	var filled []homeSection
	total := 0
	for _, s := range sections {
		if s.to > s.from {
			filled = append(filled, s)
			total += s.to - s.from
		}
	}
	title := "PROJETOS"
	if len(filled) == 1 {
		title = filled[0].title
	}
	inner := width - layoutOverhead
	cols := tableColumns(inner)
	var lines []string
	focus := -1
	for _, s := range filled {
		if len(filled) > 1 {
			lines = append(lines, "  "+StyleMuted.Bold(true).Render(s.title)+StyleMuted.Render(" "+strconv.Itoa(s.to-s.from)))
		}
		for i := s.from; i < s.to; i++ {
			if i == a.cursor {
				focus = len(lines)
			}
			lines = append(lines, a.renderProjectRow(cols, projects[i], i == a.cursor))
		}
	}
	view := maxInt(1, height-2)
	start := 0
	if len(lines) > view {
		start = maxInt(0, minInt(focus-view/2, len(lines)-view))
	}
	end := minInt(start+view, len(lines))
	bar := scrollbarColumn(len(lines), view, start, end-start)
	rows := make([]string, 0, end-start)
	for i := start; i < end; i++ {
		rows = append(rows, padRightVisible(lines[i], inner-1)+bar[i-start])
	}
	return panelBox(panelTitle(title, strconv.Itoa(total)), insetLines(rows), width, height, focus >= 0)
}

// ─── o terminal em pixel ────────────────────────────────────────────────────

// Estados do desenho. A palavra do estado sempre acompanha: o desenho reforça.
const (
	termRun  = "run"
	termBad  = "bad"
	termWarn = "warn"
	termGit  = "git"
	termLoad = "load"
	termOff  = "off"
)

func terminalState(p core.Project) string {
	r, ok := projectReason(p)
	switch {
	case ok && !r.urgent:
		return termGit
	case ok && (strings.Contains(r.text, "reiniciando") || r.text == "projeto degradado"):
		return termWarn
	case ok:
		return termBad
	case p.Status == core.StatusRunning:
		return termRun
	}
	return termOff
}

// terminalPixels monta o quadro: 16×12 com as letras de inkFor. A tela útil vai
// de x=2 a x=13 e de y=1 a y=7. Todo quadro mantém a forma legível parada.
func terminalPixels(state string, frame int) []string {
	g := make([][]byte, 12)
	for i := range g {
		g[i] = []byte("................")
	}
	px := func(c byte, x, y, w int) {
		for i := x; i < x+w && i < pixelArtW; i++ {
			g[y][i] = c
		}
	}
	px('m', 1, 0, 14)
	for y := 1; y <= 8; y++ {
		px('m', 0, y, 16)
	}
	px('m', 1, 9, 14)
	px('m', 6, 10, 4)
	px('m', 4, 11, 8)
	for y := 1; y <= 7; y++ {
		px('d', 1, y, 14)
	}
	led := byte('d')
	on := frame%10 < 6
	switch state {
	case termRun: // linhas de log subindo
		led = 's'
		widths := []int{9, 5, 11, 0, 7, 10, 4, 8, 0, 6}
		for i := 0; i < 4; i++ {
			k := (frame/5 + i) % len(widths)
			ink := byte('a')
			if k%3 == 0 {
				ink = 's'
			}
			px(ink, 2, 1+2*i, widths[k])
		}
	case termBad: // exclamação; apaga só o ponto, para o quadro nunca ficar mudo
		led = 'r'
		for y := 2; y <= 4; y++ {
			px('r', 7, y, 2)
		}
		if on {
			px('r', 7, 6, 2)
		}
	case termWarn: // pulso viajando na linha
		led = 'y'
		peak := frame % 12
		for x := 0; x < 12; x++ {
			y := 4
			if x == peak {
				y = 2
			} else if x == peak+1 {
				y = 6
			}
			px('y', 2+x, y, 1)
		}
	case termGit: // diff com cursor
		led = 'a'
		px('s', 2, 2, 8)
		px('r', 2, 4, 5)
		px('s', 2, 6, 3)
		if on {
			px('w', 6, 6, 1)
		}
	case termLoad: // barra enchendo
		led = 'y'
		px('m', 2, 4, 12)
		px('y', 2, 4, 1+frame/2%12)
	default:
		px('m', 2, 6, 2)
	}
	px(led, 13, 8, 1)
	out := make([]string, len(g))
	for i := range g {
		out[i] = string(g[i])
	}
	return out
}

func terminalArt(state string, frame int) []string {
	return renderPixels(terminalPixels(state, frame), func(c byte, _ int) (lipgloss.Color, bool) {
		return inkFor(c, ColorAccent)
	})
}
