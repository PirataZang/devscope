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

// Cabeçalho do projeto: em que projeto você está e os módulos da área, numa
// faixa no topo. O conteúdo fica com a largura inteira do terminal.

// headerArt: há espaço para a faixa alta, com a ilustração do módulo. Sem ele
// sobram duas linhas: projeto e módulos.
func (a *App) headerArt() bool { return a.height >= 40 && a.width >= 100 }

func (a *App) headerHeight() int {
	if a.headerArt() {
		return pixelArtH + 2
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

	accent := tabAccentColor(a.tab)
	inner := width - pixelArtW - 7 // moldura, margens e o vão depois do desenho
	text := []string{a.headerTitle(p, inner), "", ""}
	if p != nil {
		text[1] = headerPlace(p, inner)
	}
	nav := a.headerNav(inner, 3)
	text = append(text, nav...)
	if summary := ""; p != nil && len(nav) < 3 {
		if summary = tabSummary(p, a.tab); summary != "" {
			text = append(text, StyleMuted.Render(truncate(summary, inner)))
		}
	}
	body := make([]string, pixelArtH)
	for i, px := range tabArtFrame(a.tab, a.animFrame) {
		line := "  " + px + "  "
		if i < len(text) {
			line += text[i]
		}
		body[i] = padRightVisible(line, width-2)
	}
	return framed("devscope "+versionLabel(), body, width-2, pixelArtH, true, accent, mixColor(accent, ColorBorder, .6))
}

// headerTitle: projeto e estado à esquerda, servidor à direita. O servidor é o
// primeiro a sair quando falta largura.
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
	host := StyleMuted.Render(moduleHostname())
	if lipgloss.Width(left)+lipgloss.Width(host)+2 > width {
		return truncateVisible(left, width)
	}
	return joinWithSpacer(left, host, width)
}

// headerPlace: branch e pasta. A pasta perde o começo, que é a parte comum.
func headerPlace(p *core.Project, width int) string {
	line := ""
	if p.Git != nil && p.Git.Branch != "" {
		line = headerBranch(p, width/2) + "   "
	}
	return line + StyleMuted.Render(elideLeft(shortenPath(p.Path), maxInt(8, width-lipgloss.Width(line))))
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
