package ui

import (
	"slices"
	"strconv"
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/devscope/devscope/internal/collectors"
	"github.com/devscope/devscope/internal/core"
	"github.com/devscope/devscope/pkg/version"
)

// Cabeçalho do projeto: em que projeto você está e os módulos da área, cada um
// num bloco com a própria ilustração. O conteúdo fica com a largura inteira.

// tileH é a altura do bloco: moldura, ilustração e nome.
const tileH = pixelArtH + 3

// headerArt: há espaço para os blocos. A área maior tem cinco módulos, que com
// a coluna de fatos pedem 120 colunas. Sem isso o menu vira uma linha de texto.
func (a *App) headerArt() bool { return a.height >= 40 && a.width >= 120 }

func (a *App) headerHeight() int {
	if a.headerArt() {
		return tileH + 1
	}
	return 2
}

func (a *App) renderProjectHeader() string {
	width := a.width
	if width <= 0 {
		width = 80
	}
	p := a.currentProject()
	if !a.headerArt() {
		return a.headerTitle(p, width) + "\n" + truncateVisible(a.headerNav(width, 1)[0], width)
	}

	// Com todas as áreas na tela não há largura para um bloco por módulo: fica
	// o do módulo ativo, e os outros viram texto ao lado.
	tabs := []Tab{a.tab}
	scope := a.navScope()
	if len(scope) == 1 {
		tabs = tabs[:0]
		for _, t := range scope[0].tabs {
			if a.tabVisible(t) {
				tabs = append(tabs, t)
			}
		}
	}
	inner := pixelArtW
	if len(tabs)*(pixelArtW+5)+36 <= width {
		inner += 2
	}
	blocks := make([]string, 0, 2*len(tabs)+1)
	for _, t := range tabs {
		blocks = append(blocks, a.headerTile(t, inner), " ")
	}
	room := width - len(tabs)*(inner+3) - 1

	var side []string
	if p != nil {
		if p.Git != nil && p.Git.Branch != "" {
			side = append(side, headerBranch(p, room))
		}
		side = append(side, StyleMuted.Render(elideLeft(shortenPath(p.Path), room)))
	}
	side = append(side, "")
	if len(scope) == 1 {
		side = append(side, lipgloss.NewStyle().Foreground(scope[0].color).Bold(true).Render(scope[0].title))
		if p != nil {
			side = append(side, StyleMuted.Render(truncate(tabSummary(p, a.tab), room)))
		}
		if hint := a.hiddenHint(); hint != "" {
			side = append(side, "", hint)
		}
	} else {
		side = append(side, a.headerNav(room, tileH-1-len(side))...)
	}
	for i := range side {
		side[i] = " " + truncateVisible(side[i], room)
	}
	blocks = append(blocks, "\n"+strings.Join(side, "\n"))
	return a.headerTitle(p, width) + "\n" + lipgloss.JoinHorizontal(lipgloss.Top, blocks...)
}

// headerTile é o bloco de um módulo. Só o ativo tem cor, movimento e o nome
// numa barra cheia; nos outros a ilustração fica apagada.
func (a *App) headerTile(t Tab, inner int) string {
	active := t == a.tab
	accent := tabAccentColor(t)
	art, name := tabArtDim(t), StyleMuted
	if active {
		art = tabArtFrame(t, a.animFrame)
		name = lipgloss.NewStyle().Foreground(ColorBg).Background(accent).Bold(true)
	}
	center := func(s string) string {
		left := (inner - lipgloss.Width(s)) / 2
		return padRightVisible(strings.Repeat(" ", left)+s, inner)
	}
	body := make([]string, 0, tileH-2)
	for _, l := range art {
		body = append(body, center(l))
	}
	body = append(body, name.Render(center(t.String())))
	return framed("", body, inner, len(body), active, accent, mixColor(accent, ColorBorder, .4))
}

// headerTitle: projeto e estado à esquerda, versão e servidor à direita, que
// são os primeiros a sair quando falta largura.
func (a *App) headerTitle(p *core.Project, width int) string {
	name := "projeto"
	if p != nil {
		name = p.Name
	}
	left := pill(truncate(name, maxInt(8, width/2)), ColorPrimary)
	if p != nil {
		left += "  " + projectStatusStyle(p.Status).Render(statusLabel(p.Status, a.animFrame)) +
			"  " + healthChip(p.Health, a.animFrame)
		if !a.headerArt() && p.Git != nil && p.Git.Branch != "" {
			left += "  " + headerBranch(p, 28)
		}
	}
	host := StyleMuted.Render("devscope " + versionLabel() + " · " + moduleHostname())
	if lipgloss.Width(left)+lipgloss.Width(host)+2 > width {
		return truncateVisible(left, width)
	}
	return joinWithSpacer(left, host, width)
}

func headerBranch(p *core.Project, width int) string {
	return lipgloss.NewStyle().Foreground(ColorWarning).Render("⑂ " + truncate(p.Git.Branch, maxInt(8, width-2)))
}

// headerNav lista os módulos que fazem sentido para o projeto, em até `room`
// linhas. Área sem módulo não deixa rótulo órfão, e a linha da aba ativa nunca
// fica de fora.
func (a *App) headerNav(width, room int) []string {
	rows, active := []string{""}, 0
	add := func(item, gap string) {
		last := len(rows) - 1
		switch {
		case rows[last] == "":
			rows[last] = item
		case lipgloss.Width(rows[last])+lipgloss.Width(gap)+lipgloss.Width(item) > width:
			rows = append(rows, item)
		default:
			rows[last] += gap + item
		}
	}
	for _, g := range a.navScope() {
		label := lipgloss.NewStyle().Foreground(g.color).Bold(true).Render(g.title) + " "
		for _, t := range g.tabs {
			if !a.tabVisible(t) {
				continue
			}
			// O rótulo anda grudado no primeiro módulo da área.
			gap := " "
			if label != "" {
				gap = "   "
			}
			add(label+a.headerTab(t), gap)
			label = ""
			if t == a.tab {
				active = len(rows) - 1
			}
		}
	}
	if hint := a.hiddenHint(); hint != "" {
		add(hint, "   ")
	}
	if len(rows) > room {
		start := minInt(maxInt(0, active-room+1), len(rows)-room)
		rows = rows[start : start+room]
	}
	return rows
}

// headerTab é o módulo na faixa; o ativo vira pílula na cor da área.
func (a *App) headerTab(t Tab) string {
	if t == a.tab {
		return pill(tabGlyph(t)+" "+t.String(), tabAccentColor(t))
	}
	icon := lipgloss.NewStyle().Foreground(tabAccentColor(t)).Bold(true)
	name := StyleMuted
	// Módulo que só está na tela porque o `t` está ligado aparece apagado: é o
	// que ensina, sem legenda, por que ele não estava ali antes.
	if a.showAllModules && !a.moduleCaps.relevant(t) {
		icon, name = icon.Faint(true), name.Faint(true)
	}
	return " " + icon.Render(tabGlyph(t)) + " " + name.Render(t.String()) + " "
}

// versionLabel: o git describe já traz o "v" (v1.7.4); o build sem tag não.
func versionLabel() string { return "v" + strings.TrimPrefix(version.Version, "v") }

// healthChip: glifo + rótulo numa cor só. Glifos distintos por estado — cor
// sozinha não resolve em terminal sem cor nem para quem não distingue.
func healthChip(h core.HealthStatus, frame int) string {
	glyph, st := healthGlyph(h, frame)
	switch h {
	case core.HealthHealthy:
		return st.Render(glyph + " ok")
	case core.HealthUnhealthy:
		return st.Render(glyph + " falha")
	default:
		return st.Render(glyph + " n/a")
	}
}

// navScope: dentro de um módulo o cabeçalho mostra só a área dele; as outras
// estão a um esc, na tela do projeto. Na Visão Geral detalhada e nos módulos
// fora do menu (Logs, JSON, JWT) aparecem todas.
func (a *App) navScope() []navGroup {
	for _, g := range hubAreas() {
		if slices.Contains(g.tabs, a.tab) {
			return []navGroup{g}
		}
	}
	return navGroups()
}

// hiddenHint é a promessa de que nada sumiu: quantos módulos estão fora e qual
// tecla os traz de volta.
func (a *App) hiddenHint() string {
	if a.showAllModules {
		return StyleMuted.Render("todos os módulos ") + StyleKey.Render("t")
	}
	n := 0
	for _, g := range a.navScope() {
		for _, t := range g.tabs {
			if !a.tabVisible(t) {
				n++
			}
		}
	}
	if n == 0 {
		return ""
	}
	return StyleMuted.Render("⋯ "+strconv.Itoa(n)+" "+plural(n, "oculto", "ocultos")+" ") + StyleKey.Render("t")
}

type navGroup struct {
	title string
	color lipgloss.Color
	tabs  []Tab
}

// navGroups são as cinco categorias da navegação. Os nomes antigos —
// SCOPE, AUTOMATION, MANAGER, TUNNEL, TOOLS — não diziam o que havia dentro:
// "MANAGER" era Swarm e Kubernetes, e "TOOLS" era um saco com cinco coisas sem
// relação. Agora cada rótulo responde a uma pergunta do usuário:
//
//	PROJETO   o que é isto aqui?
//	CÓDIGO    o que mudou e o que roda em cima do código?
//	EXECUÇÃO  o que está no ar?
//	REDE      por onde se chega?
//	DADOS     com o que eu falo?
//
// A cor do grupo é a cor de destaque do módulo no app inteiro
// (tabAccentColor): cabeçalho do módulo, borda da cabeçalho, foco do painel. São
// cinco, uma por categoria — não uma por módulo.
func navGroups() []navGroup {
	return []navGroup{
		{"PROJETO", ColorAccent, []Tab{TabOverview}},
		{"CÓDIGO", ColorWarning, []Tab{TabGit, TabWorktrees, TabReleases, TabActions, TabJenkins}},
		{"EXECUÇÃO", ColorDocker, []Tab{TabTasks, TabContainers, TabSwarm, TabKubernetes}},
		{"REDE", ColorPrimary, []Tab{TabNginx, TabCloudflare, TabNgrok, TabCFTunnel}},
		{"DADOS", ColorPink, []Tab{TabAPI, TabDatabase}},
	}
}

func navGroupColorForTab(t Tab) lipgloss.Color {
	for _, g := range navGroups() {
		for _, tab := range g.tabs {
			if tab == t {
				return g.color
			}
		}
	}
	return ColorHighlight
}

func meterBar(pct float64, width int) string {
	if width <= 0 {
		return ""
	}
	if pct < 0 {
		pct = 0
	}
	if pct > 100 {
		pct = 100
	}
	bar := collectors.BrailleBar(pct/100.0, width)
	st := StyleMetricCPU
	switch {
	case pct >= 80:
		st = StyleUnhealthy
	case pct >= 50:
		st = StyleMetricRAM
	}
	return st.Render(bar)
}

func navGroupLabel(title string, width int, accent lipgloss.Color) string {
	return lipgloss.NewStyle().Foreground(accent).Bold(true).Render(truncate(title, width))
}

func tabAccentColor(t Tab) lipgloss.Color {
	// Abas ocultas do menu (Logs/JSON/JWT) mantêm cor própria.
	switch t {
	case TabLogs:
		return ColorAccent
	case TabJSON:
		return ColorWarning
	case TabJWT:
		return ColorSuccess
	}
	return navGroupColorForTab(t)
}

func tabGlyph(t Tab) string {
	switch t {
	case TabOverview:
		return "⌂"
	case TabGit:
		return "⑂"
	case TabWorktrees:
		return "⇌"
	case TabTasks:
		return "»"
	case TabReleases:
		return "⇡"
	case TabContainers:
		return "▣"
	case TabKubernetes:
		return "⎈"
	case TabSwarm:
		return "⬡"
	case TabLogs:
		return "≡"
	case TabAPI:
		return "↯"
	case TabDatabase:
		return "▤"
	case TabJSON:
		return "{"
	case TabJWT:
		return "⚿"
	case TabNgrok:
		return "⇪"
	case TabCFTunnel:
		return "☁"
	case TabJenkins:
		return "⚙"
	case TabActions:
		return "▶"
	case TabNginx:
		return "◈"
	case TabCloudflare:
		return "⇅"
	default:
		return "·"
	}
}
