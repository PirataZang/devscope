package ui

import (
	"strconv"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/devscope/devscope/internal/core"
)

// A tela do projeto: quatro áreas em vez de uma barra com dezesseis módulos.
//
// Cada área resume o que há nela, então dá para saber onde entrar sem entrar.
// A antiga Visão Geral (containers, disco, saúde) continua inteira na tecla `v`.
// Ver docs/DESIGN.md §1.8.

// hubAreas são os grupos da navegação menos PROJETO, que é esta tela.
func hubAreas() []sidebarGroup { return sidebarGroups()[1:] }

// hubIcons: o módulo que empresta o desenho a cada área.
var hubIcons = []Tab{TabGit, TabContainers, TabNginx, TabDatabase}

// focusHub deixa a tela do projeto com o cursor no módulo t.
func (a *App) focusHub(t Tab) {
	for i, g := range hubAreas() {
		for _, x := range g.tabs {
			if x == t {
				a.hubArea, a.hubTab = i, t
				return
			}
		}
	}
}

// hubModules separa os módulos da área entre os do projeto e os de fora.
func (a *App) hubModules(area int) (on, off []Tab) {
	for _, t := range hubAreas()[area].tabs {
		if a.tabVisible(t) {
			on = append(on, t)
		} else {
			off = append(off, t)
		}
	}
	return on, off
}

// hubCursor é a posição do cursor na lista. A sondagem pode esconder o módulo
// em que ele estava: aí volta ao primeiro.
func (a *App) hubCursor(on []Tab) int {
	for i, t := range on {
		if t == a.hubTab {
			return i
		}
	}
	return 0
}

// openHub abre a tela do projeto já no módulo que resolve o que ele pede.
func (a *App) openHub(p core.Project) tea.Cmd {
	cmd := a.openProject(p, TabOverview)
	a.focusHub(TabGit)
	if r, ok := projectReason(p); ok {
		a.focusHub(r.tab)
	}
	return cmd
}

func (a *App) setHubArea(area int) {
	n := len(hubAreas())
	a.hubArea = (area + n) % n
	if on, _ := a.hubModules(a.hubArea); len(on) > 0 {
		a.hubTab = on[0]
	}
}

// handleHubKeys trata a tela do projeto; o que não é dela segue para as teclas
// comuns da visão de projeto (tab, t, shift+E…).
func (a *App) handleHubKeys(msg tea.KeyMsg, p *core.Project) (tea.Cmd, bool) {
	if a.overviewDetail {
		switch msg.String() {
		case "v", "esc":
			a.overviewDetail = false
			return nil, true
		}
		return a.handleOverviewKeys(msg, p)
	}
	on, _ := a.hubModules(a.hubArea)
	cur := a.hubCursor(on)
	switch key := msg.String(); key {
	case "1", "2", "3", "4":
		a.setHubArea(int(key[0] - '1'))
	case "left":
		a.setHubArea(a.hubArea - 1)
	case "right":
		a.setHubArea(a.hubArea + 1)
	case "up", "k":
		if cur > 0 {
			a.hubTab = on[cur-1]
		}
	case "down", "j":
		if cur < len(on)-1 {
			a.hubTab = on[cur+1]
		}
	case "enter":
		if len(on) > 0 {
			return a.switchProjectTab(on[cur], p), true
		}
	case "v":
		a.overviewDetail = true
		return a.loadDisk(p), true
	case "/":
		a.openJump()
	case "r":
		a.snapshot = a.store.Get()
		return a.probeModuleCaps(p), true
	default:
		return nil, false
	}
	return nil, true
}

func (a *App) renderHub(p *core.Project) string {
	w, h := maxInt(40, a.width), a.projectPanelHeight()
	icons := h >= 27 && w >= 84

	rows := a.hubHeader(p, w, icons)
	rows = append(rows, strings.Split(a.renderHubAreas(p, w, icons), "\n")...)
	rows = append(rows, a.renderHubModules(p, w, h-len(rows))...)

	// Sobra de altura vira detalhe do que está no ar, no vocabulário da
	// tela inicial; o que não existe não vira moldura vazia.
	if rem := h - len(rows); rem >= 4 && len(p.Containers) > 0 {
		block := a.selectedContainerBlock(*p, w-2, minInt(rem-1, len(p.Containers)+1))
		rows = append(append(rows, ""), block...)
	}
	if rem := h - len(rows); rem >= 4 && len(p.HealthChecks) > 0 {
		rows = append(append(rows, ""), a.selectedProbeBlock(*p, w-2, rem-1)...)
	}
	rows = fitExactLines(rows, h)
	for i := range rows {
		rows[i] = truncateVisible(rows[i], w)
	}
	body := strings.Join(rows, "\n")
	if !a.projectCompact() {
		body += "\n"
	}
	return body + "\n" + a.renderStatusBar(a.projectHints(a.projectCompact()))
}

func (a *App) hubHeader(p *core.Project, width int, icons bool) []string {
	state := projectStatusStyle(p.Status).Render(projectStatusWord(p.Status))
	if r, ok := projectReason(*p); ok {
		state += StyleMuted.Render(" · ") + StyleNormal.Render(r.text)
	}
	branch := StyleMuted.Render("branch ") + StyleAccent.Render(projectBranch(*p))
	stack := strings.Join(selectedStackFacts(*p), StyleMuted.Render(" · "))
	if stack == "" {
		stack = StyleMuted.Render(emDash)
	}
	if !icons {
		return []string{pill(p.Name, ColorPrimary) + " " + state, " " + branch + "   " + stack}
	}
	term := terminalState(*p)
	if a.composeRunning {
		term = termLoad
	}
	side := []string{
		StyleNormal.Bold(true).Render(p.Name),
		state,
		"",
		branch,
		StyleMuted.Render("stack  ") + stack,
		StyleMuted.Render(elideLeft(shortenPath(p.Path), maxInt(10, width-pixelArtW-4))),
	}
	rows := make([]string, 0, pixelArtH+1)
	for i, px := range terminalArt(term, a.animFrame) {
		rows = append(rows, " "+px+"  "+side[i])
	}
	return append(rows, "")
}

func (a *App) renderHubAreas(p *core.Project, width int, icons bool) string {
	areas := hubAreas()
	tileH := 4
	if icons {
		tileH += pixelArtH
	}
	tiles := make([]string, 0, 2*len(areas))
	used := 0
	for i, g := range areas {
		tileW := (width - used - (len(areas) - 1 - i)) / (len(areas) - i)
		used += tileW + 1
		if i > 0 {
			tiles = append(tiles, " ")
		}
		var lines []string
		if icons {
			frame := 0 // só a área selecionada se move
			if i == a.hubArea {
				frame = a.animFrame
			}
			for _, l := range tabArtFrame(hubIcons[i], frame) {
				lines = append(lines, " "+l)
			}
		}
		name := StyleNormal.Bold(true).Render(g.title)
		if i == a.hubArea {
			name = lipgloss.NewStyle().Foreground(g.color).Bold(true).Render(g.title)
		}
		lines = append(lines,
			" "+StyleKey.Render(string(rune('1'+i)))+" "+name,
			" "+StyleMuted.Render(areaSummary(p, i)))
		tiles = append(tiles, panelBox("", lines, tileW, tileH, i == a.hubArea))
	}
	return lipgloss.JoinHorizontal(lipgloss.Top, tiles...)
}

func (a *App) renderHubModules(p *core.Project, width, room int) []string {
	on, off := a.hubModules(a.hubArea)
	cur := a.hubCursor(on)
	inner := width - layoutOverhead
	var lines []string
	for i, t := range on {
		name := padRight(tabGlyph(t)+" "+t.String(), 16)
		text := truncate(tabSummary(p, t), maxInt(8, inner-20))
		if i == cur {
			line := padRightVisible(" "+name+" "+text, inner-1)
			lines = append(lines, StyleKey.Render("▌")+lipgloss.NewStyle().
				Foreground(ColorText).Background(ColorSelBg).Bold(true).Render(line))
			continue
		}
		lines = append(lines, "  "+StyleNormal.Render(name)+" "+StyleMuted.Render(text))
	}
	if len(on) == 0 {
		lines = append(lines, "  "+StyleMuted.Render("este projeto não usa nada desta área"))
	}
	if len(off) > 0 {
		names := make([]string, len(off))
		for i, t := range off {
			names[i] = t.String()
		}
		lines = append(lines, "  "+StyleKey.Render("t")+StyleMuted.Render(" mostra "+strings.Join(names, ", ")))
	}
	height := minInt(len(lines)+2, maxInt(3, room))
	if view := height - 2; len(lines) > view {
		start := maxInt(0, minInt(cur-view/2, len(lines)-view))
		lines = lines[start : start+view]
	}
	return strings.Split(panelBox(hubAreas()[a.hubArea].title, insetLines(lines), width, height, true), "\n")
}

// areaSummary é a linha do cartão: o dado que faz alguém entrar naquela área.
func areaSummary(p *core.Project, area int) string {
	switch area {
	case 0:
		return tabSummary(p, TabGit)
	case 1:
		if r, ok := projectReason(*p); ok && r.urgent {
			return r.text
		}
		if n := maxInt(p.ContainerCount, len(p.Containers)); n > 0 {
			return strconv.Itoa(n) + " " + plural(n, "container", "containers")
		}
		return "nenhum container"
	case 2:
		if e := endpointLabel(*p); e != emDash {
			return e
		}
		return "sem porta aberta"
	}
	return "API e banco"
}

// tabSummary só usa o que a varredura já trouxe: nada de sondar no render.
func tabSummary(p *core.Project, t Tab) string {
	switch t {
	case TabGit:
		if p.Git == nil || !p.Git.IsRepo {
			return "sem repositório"
		}
		if text := pendingText(*p); text != "" {
			return text
		}
		return "tudo em dia"
	case TabWorktrees:
		return "uma pasta por branch"
	case TabReleases:
		return "versões e tags"
	case TabActions:
		return "workflows do GitHub"
	case TabJenkins:
		return "jobs do servidor"
	case TabTasks:
		return "scripts do projeto"
	case TabContainers:
		names := make([]string, 0, len(p.Containers))
		for _, c := range p.Containers {
			names = append(names, sanitizeTerminalLine(c.Name))
		}
		if len(names) > 0 {
			return strings.Join(names, ", ")
		}
		if p.ContainerCount > 0 {
			return strconv.Itoa(p.ContainerCount) + " " + plural(p.ContainerCount, "container", "containers")
		}
		return "nenhum container"
	case TabSwarm:
		return "stacks e services"
	case TabKubernetes:
		return "manifests e pods"
	case TabNginx:
		if len(p.Domains) > 0 {
			return endpointLabel(*p)
		}
		return "domínios e rotas"
	case TabCloudflare:
		return "tráfego, DNS e segurança"
	case TabNgrok, TabCFTunnel:
		return "expor o ambiente local"
	case TabAPI:
		return "requisições HTTP"
	case TabDatabase:
		return "consultas SQL"
	}
	return ""
}
