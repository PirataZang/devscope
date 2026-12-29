package ui

import (
	"fmt"
	"path"
	"sort"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
	"github.com/devscope/devscope/internal/collectors"
	"github.com/devscope/devscope/internal/core"
)

// cellGlyph is the keifu-style rounded-curve mapping — ╭╮╰╯ for branch/merge
// points instead of the diagonal /\ git's own --graph output uses.
func cellGlyph(k cellType, isHead bool) rune {
	switch k {
	case cellPipe:
		return '│'
	case cellCommit:
		if isHead {
			return '◉'
		}
		return '●'
	case cellBranchRight:
		return '╭'
	case cellBranchLeft:
		return '╮'
	case cellMergeRight:
		return '╰'
	case cellMergeLeft:
		return '╯'
	case cellHorizontal:
		return '─'
	case cellHorizontalPipe:
		return '┼'
	case cellTeeRight:
		return '├'
	case cellTeeLeft:
		return '┤'
	case cellTeeUp:
		return '┴'
	default:
		return ' '
	}
}

func renderGraphCells(cells []graphCell, isHead bool) string {
	var b strings.Builder
	for _, c := range cells {
		if c.kind == cellEmpty {
			b.WriteByte(' ')
			continue
		}
		color := graphLaneGlyphColor(c.color)
		if c.kind == cellHorizontalPipe {
			color = graphLaneGlyphColor(c.pipeColor)
		}
		style := lipgloss.NewStyle().Foreground(color).Bold(true)
		b.WriteString(style.Render(string(cellGlyph(c.kind, isHead))))
	}
	return b.String()
}

// graphCommitIcon picks a small marker from common conventional-commit
// keywords — purely cosmetic, falls back to a plain bullet.
// graphCommitIcon: só glifos de 1 coluna. Emoji mede 2 colunas nas libs e 1 na
// maioria dos terminais, e desalinhava a grade inteira do grafo.
func graphCommitIcon(subject string) string {
	s := strings.ToLower(subject)
	switch {
	case strings.HasPrefix(s, "merge"):
		return StyleAccent.Render("⑂")
	case strings.Contains(s, "security"):
		return StyleUnhealthy.Render("⚿")
	case strings.HasPrefix(s, "fix") || strings.Contains(s, "bug"):
		return StyleWarning.Render("⚠")
	case strings.HasPrefix(s, "feat") || strings.HasPrefix(s, "add"):
		return StyleHealthy.Render("✚")
	case strings.HasPrefix(s, "docs") || strings.HasPrefix(s, "doc"):
		return StyleMuted.Render("≡")
	case strings.HasPrefix(s, "chore") || strings.HasPrefix(s, "refactor"):
		return StyleMuted.Render("⚙")
	case strings.HasPrefix(s, "test"):
		return StyleMuted.Render("✓")
	default:
		return " " // o nó do grafo já marca a linha
	}
}

// renderGitGraphRefBadges: branches e tags como pílulas. Duas cabem sem
// empurrar o assunto; a lista inteira está no detalhe.
func renderGitGraphRefBadges(refs []string) string {
	var out []string
	for i, r := range refs {
		if i == 2 {
			out = append(out, StyleMuted.Render(fmt.Sprintf("+%d", len(refs)-2)))
			break
		}
		color := ColorPink
		if tag, ok := strings.CutPrefix(r, "tag: "); ok {
			r, color = tag, ColorWarning
		} else if strings.HasPrefix(r, "origin/") || strings.HasPrefix(r, "upstream/") {
			color = ColorMuted
		}
		out = append(out, pill(truncate(r, 24), color))
	}
	return strings.Join(out, " ")
}

type gitGraphDetailMsg struct {
	gen   int
	hash  string
	msg   string
	files []collectors.GitCommitFileStat
}

// gitGraphFocus is which of the three graph panes takes the arrow keys.
type gitGraphFocus int

const (
	gitGraphFocusCommits gitGraphFocus = iota
	gitGraphFocusDetail
	gitGraphFocusFiles
)

const gitGraphPaneCount = 3

func (a *App) openGitGraph(p *core.Project) tea.Cmd {
	a.gitSubview = gitSubviewGraph
	a.gitGraphFocus = gitGraphFocusCommits
	a.gitGraphBranchRef = ""
	a.gitGraphBranchPicker = false
	return a.reloadGitGraph(p)
}

// reloadGitGraph re-walks the DAG honouring the active branch filter, so both
// the initial open and `r` share one path.
func (a *App) reloadGitGraph(p *core.Project) tea.Cmd {
	a.gitGraphCursor = 0
	a.gitGraphScroll = 0
	var refs []string
	if a.gitGraphBranchRef != "" {
		refs = []string{a.gitGraphBranchRef}
	}
	commits := collectors.GitLogDAG(p.Path, 300, refs...)
	a.gitGraphLayout = buildGraphLayout(commits)
	if i := a.nextGitGraphCommitRow(-1); i >= 0 {
		a.gitGraphCursor = i
	}
	a.gitGraphDetailHash = ""
	a.gitGraphDetailMsg = ""
	a.gitGraphDetailFiles = nil
	return a.requestGitGraphDetail(p)
}

func (a *App) gitGraphNodes() []graphNode {
	return a.gitGraphLayout.nodes
}

func (a *App) selectedGitGraphNode() (graphNode, bool) {
	nodes := a.gitGraphNodes()
	if a.gitGraphCursor < 0 || a.gitGraphCursor >= len(nodes) {
		return graphNode{}, false
	}
	n := nodes[a.gitGraphCursor]
	if n.commit == nil {
		return graphNode{}, false
	}
	return n, true
}

func (a *App) nextGitGraphCommitRow(from int) int {
	nodes := a.gitGraphNodes()
	for i := from + 1; i < len(nodes); i++ {
		if nodes[i].commit != nil {
			return i
		}
	}
	return -1
}

func (a *App) prevGitGraphCommitRow(from int) int {
	nodes := a.gitGraphNodes()
	for i := from - 1; i >= 0; i-- {
		if nodes[i].commit != nil {
			return i
		}
	}
	return -1
}

func (a *App) requestGitGraphDetail(p *core.Project) tea.Cmd {
	a.gitGraphDetailScroll = 0
	a.gitGraphDetailHScroll = 0
	a.gitGraphFilesScroll = 0
	a.gitGraphFilesHScroll = 0
	node, ok := a.selectedGitGraphNode()
	if !ok {
		a.gitGraphDetailHash = ""
		return nil
	}
	a.gitGraphDetailGen++
	gen := a.gitGraphDetailGen
	hash := node.commit.Hash
	path := p.Path
	return func() tea.Msg {
		msg := collectors.CollectCommitFullMessage(path, hash)
		files := collectors.CollectCommitFileStats(path, hash)
		return gitGraphDetailMsg{gen: gen, hash: hash, msg: msg, files: files}
	}
}

func (a *App) handleGitGraphDetail(msg gitGraphDetailMsg) {
	if msg.gen != a.gitGraphDetailGen {
		return
	}
	a.gitGraphDetailHash = msg.hash
	a.gitGraphDetailMsg = msg.msg
	a.gitGraphDetailFiles = msg.files
}

// gitGraphScrollBy moves the focused pane's vertical offset; the render pass
// clamps the upper bound once it knows the pane's height.
func (a *App) gitGraphScrollBy(delta int) {
	switch a.gitGraphFocus {
	case gitGraphFocusDetail:
		a.gitGraphDetailScroll = maxInt(0, a.gitGraphDetailScroll+delta)
	case gitGraphFocusFiles:
		a.gitGraphFilesScroll = maxInt(0, a.gitGraphFilesScroll+delta)
	}
}

func (a *App) gitGraphHScrollBy(delta int) {
	switch a.gitGraphFocus {
	case gitGraphFocusDetail:
		a.gitGraphDetailHScroll = maxInt(0, a.gitGraphDetailHScroll+delta)
	case gitGraphFocusFiles:
		a.gitGraphFilesHScroll = maxInt(0, a.gitGraphFilesHScroll+delta)
	}
}

func (a *App) handleGitGraphKeys(msg tea.KeyMsg, p *core.Project) (tea.Model, tea.Cmd) {
	if a.gitGraphBranchPicker {
		return a.handleGitGraphBranchPickerKeys(msg, p)
	}
	switch msg.String() {
	case "esc", "q":
		a.gitSubview = gitSubviewMain
		return a, nil
	case "tab":
		a.gitGraphFocus = (a.gitGraphFocus + 1) % gitGraphPaneCount
	case "shift+tab":
		a.gitGraphFocus = (a.gitGraphFocus + gitGraphPaneCount - 1) % gitGraphPaneCount
	case "B":
		a.openGitGraphBranchPicker()
	case "up", "k":
		if a.gitGraphFocus != gitGraphFocusCommits {
			a.gitGraphScrollBy(-1)
			return a, nil
		}
		if i := a.prevGitGraphCommitRow(a.gitGraphCursor); i >= 0 {
			a.gitGraphCursor = i
			return a, a.requestGitGraphDetail(p)
		}
	case "down", "j":
		if a.gitGraphFocus != gitGraphFocusCommits {
			a.gitGraphScrollBy(1)
			return a, nil
		}
		if i := a.nextGitGraphCommitRow(a.gitGraphCursor); i >= 0 {
			a.gitGraphCursor = i
			return a, a.requestGitGraphDetail(p)
		}
	case "left", "h":
		a.gitGraphHScrollBy(-4)
	case "right", "l":
		a.gitGraphHScrollBy(4)
	case "shift+left", "H":
		a.gitGraphHScrollBy(-40)
	case "shift+right", "L":
		a.gitGraphHScrollBy(40)
	case "home":
		a.gitGraphHScrollBy(-1 << 20)
	case "pgup":
		if a.gitGraphFocus != gitGraphFocusCommits {
			a.gitGraphScrollBy(-a.gitGraphPaneViewport())
			return a, nil
		}
		a.gitGraphScroll = maxInt(0, a.gitGraphScroll-a.gitGraphViewport())
	case "pgdown":
		if a.gitGraphFocus != gitGraphFocusCommits {
			a.gitGraphScrollBy(a.gitGraphPaneViewport())
			return a, nil
		}
		a.gitGraphScroll = minInt(maxInt(0, len(a.gitGraphNodes())-1), a.gitGraphScroll+a.gitGraphViewport())
	case "r":
		return a, a.reloadGitGraph(p)
	case "enter":
		if node, ok := a.selectedGitGraphNode(); ok {
			return a, a.openGitCommitDetail(p, core.GitCommit{
				Hash:    node.commit.Hash,
				Message: node.commit.Subject,
				Author:  node.commit.Author,
				Date:    node.commit.Date,
			})
		}
	}
	return a, nil
}

// --- branch filter -------------------------------------------------------

const gitGraphAllBranches = "— todas as branches —"

// gitGraphBranchNames unions the cached branch list with any ref the graph
// itself draws, so a branch missing from the cache is still selectable.
func (a *App) gitGraphBranchNames() []string {
	seen := map[string]bool{}
	var names []string
	add := func(n string) {
		if n == "" || seen[n] {
			return
		}
		seen[n] = true
		names = append(names, n)
	}
	for _, b := range a.gitBranchesForUI() {
		add(b.Name)
	}
	for _, n := range a.gitGraphNodes() {
		if n.commit == nil {
			continue
		}
		for _, r := range n.commit.Refs {
			if strings.HasPrefix(r, "tag: ") {
				continue
			}
			add(r)
		}
	}
	sort.Strings(names)
	return names
}

func (a *App) openGitGraphBranchPicker() {
	a.gitGraphBranchOpts = append([]string{gitGraphAllBranches}, a.gitGraphBranchNames()...)
	a.gitGraphBranchCursor = 0
	for i, name := range a.gitGraphBranchOpts {
		if i > 0 && name == a.gitGraphBranchRef {
			a.gitGraphBranchCursor = i
			break
		}
	}
	a.gitGraphBranchScroll = 0
	a.gitGraphBranchFilter = ""
	a.gitGraphBranchPicker = true
}

// gitGraphBranchList is what the picker shows: the "all branches" entry plus
// the names matching the typed filter, same substring match the git screen's
// `b` filter uses.
func (a *App) gitGraphBranchList() []string {
	if len(a.gitGraphBranchOpts) == 0 {
		return nil
	}
	if a.gitGraphBranchFilter == "" {
		return a.gitGraphBranchOpts
	}
	f := strings.ToLower(a.gitGraphBranchFilter)
	out := []string{a.gitGraphBranchOpts[0]}
	for _, n := range a.gitGraphBranchOpts[1:] {
		if strings.Contains(strings.ToLower(n), f) {
			out = append(out, n)
		}
	}
	return out
}

func (a *App) handleGitGraphBranchPickerKeys(msg tea.KeyMsg, p *core.Project) (tea.Model, tea.Cmd) {
	opts := a.gitGraphBranchList()
	switch msg.String() {
	case "esc":
		a.gitGraphBranchPicker = false
	case "up":
		if a.gitGraphBranchCursor > 0 {
			a.gitGraphBranchCursor--
		}
	case "down":
		if a.gitGraphBranchCursor < len(opts)-1 {
			a.gitGraphBranchCursor++
		}
	case "backspace":
		if r := []rune(a.gitGraphBranchFilter); len(r) > 0 {
			a.gitGraphBranchFilter = string(r[:len(r)-1])
			a.gitGraphBranchCursor = 0
		}
	case "enter":
		a.gitGraphBranchPicker = false
		ref := ""
		if a.gitGraphBranchCursor > 0 && a.gitGraphBranchCursor < len(opts) {
			ref = opts[a.gitGraphBranchCursor]
		}
		a.gitGraphBranchRef = ref
		return a, a.reloadGitGraph(p)
	default:
		if len(msg.String()) == 1 {
			a.gitGraphBranchFilter += msg.String()
			a.gitGraphBranchCursor = 0
		}
	}
	return a, nil
}

func (a *App) renderGitGraphBranchPicker(width, height int) string {
	boxW := minInt(width-4, maxInt(44, width*45/100))
	innerW := maxInt(24, boxW-6)
	opts := a.gitGraphBranchList()
	// Fit the list to the branch count so a two-branch repo doesn't get a
	// half-empty modal; the cap keeps a hundred-branch one scrolling instead.
	listH := minInt(maxInt(3, len(opts)), maxInt(3, minInt(14, height-12)))

	lines := tunnelModalChrome("GIT", tabAccentColor(TabGit), "Filtrar por branch",
		"o grafo passa a percorrer só esta branch", "", innerW)
	lines = append(lines, "", StyleMuted.Render("filtro  ")+StyleNormal.Render(truncate(a.gitGraphBranchFilter, innerW-9)+"█"), "")

	a.gitGraphBranchCursor = minInt(a.gitGraphBranchCursor, maxInt(0, len(opts)-1))
	a.gitGraphBranchScroll = ensureVisible(a.gitGraphBranchCursor, a.gitGraphBranchScroll, listH, len(opts))
	start := a.gitGraphBranchScroll
	end := minInt(start+listH, len(opts))
	for i := start; i < end; i++ {
		style, prefix := StyleNormal, "  "
		if i == 0 {
			style = StyleMuted
		}
		if i > 0 && opts[i] == a.gitGraphBranchRef {
			style = StyleAccent
		}
		if i == a.gitGraphBranchCursor {
			style, prefix = StyleSelected, "▸ "
		}
		lines = append(lines, style.Render(truncate(prefix+opts[i], innerW)))
	}
	for i := end - start; i < listH; i++ {
		lines = append(lines, "")
	}
	if rem := len(opts) - end; rem > 0 {
		lines = append(lines, StyleMuted.Render(fmt.Sprintf("↓ %d abaixo", rem)))
	}
	lines = append(lines, "", StyleMuted.Render("digite filtra  ·  ↑↓ escolhe  ·  enter aplica  ·  esc cancela"))
	return tunnelModalBox(lines, boxW, len(lines), tabAccentColor(TabGit))
}

// --- rendering -----------------------------------------------------------

// gitGraphBox é o tamanho de cada painel do grafo.
type gitGraphBox struct{ listW, listH, detailW, detailH, filesW, filesH int }

// gitGraphBoxes reparte a tela. Com largura, os commits ficam à esquerda na
// altura toda e o commit e os arquivos dele à direita. Sem largura, a lista vai
// em cima, só com as linhas que tem (até 62%), e os dois dividem o resto.
func (a *App) gitGraphBoxes() gitGraphBox {
	w, h := maxInt(40, a.width), maxInt(8, a.projectPanelHeight())
	if w >= 120 && h >= 16 {
		side := w * 42 / 100
		detailH := minInt(maxInt(8, len(a.gitGraphDetailLines(side-layoutOverhead))+2), h*62/100)
		return gitGraphBox{w - side, h, side, detailH, side, h - detailH}
	}
	top := minInt(maxInt(6, len(a.gitGraphNodes())+2), h*62/100)
	return gitGraphBox{w, top, w / 2, h - top, w - w/2, h - top}
}

func (a *App) gitGraphViewport() int {
	return maxInt(1, a.gitGraphBoxes().listH-2)
}

// gitGraphPaneViewport is the visible height of the focused side pane, used
// for page-sized scroll steps.
func (a *App) gitGraphPaneViewport() int {
	b := a.gitGraphBoxes()
	if a.gitGraphFocus == gitGraphFocusFiles {
		return maxInt(1, b.filesH-2)
	}
	return maxInt(1, b.detailH-2)
}

// graphPaneLine is one row of a scrollable pane: an optional pre-styled
// gutter that stays pinned, plus plain text that scrolls horizontally.
type graphPaneLine struct {
	prefix string
	text   string
	dim    string // continuação apagada do texto; rola junto
	style  lipgloss.Style
}

// renderGraphScrollPane draws a titled box with both scroll axes over plain
// text, clamping the offsets in place now that the pane size is known.
func renderGraphScrollPane(title string, lines []graphPaneLine, vScroll, hScroll *int, width, height int, focused bool) string {
	inner := maxInt(1, height-2)
	room, maxLine := maxInt(4, width-layoutOverhead), 0
	for _, l := range lines {
		maxLine = maxInt(maxLine, lipgloss.Width(l.prefix)+lipgloss.Width(l.text+l.dim))
	}
	*vScroll = clampScroll(*vScroll, inner, len(lines))
	*hScroll = clampScroll(*hScroll, room, maxLine)

	start := *vScroll
	end := minInt(start+inner, len(lines))
	out := make([]string, 0, inner)
	for _, l := range lines[start:end] {
		cut := sliceColumns(l.text+l.dim, *hScroll, maxInt(1, room-lipgloss.Width(l.prefix)))
		main := ansi.Truncate(cut, maxInt(0, lipgloss.Width(l.text)-*hScroll), "")
		out = append(out, " "+l.prefix+l.style.Render(main)+StyleMuted.Render(strings.TrimPrefix(cut, main)))
	}
	if len(lines) > inner {
		title += fmt.Sprintf(" · ↕ %d/%d", end, len(lines))
	}
	if maxLine > room {
		title += " · ↔"
	}
	return panelBox(title, fitExactLines(out, inner), width, height, focused)
}

func (a *App) renderGitGraph(p *core.Project) string {
	w := maxInt(40, a.width)
	h := maxInt(8, a.projectPanelHeight())

	if len(a.gitGraphNodes()) == 0 {
		empty := "Sem commits para desenhar o grafo."
		if a.gitGraphBranchRef != "" {
			empty = "Sem commits em " + a.gitGraphBranchRef + " — B para trocar de branch."
		}
		view := panelBox("GIT GRAPH", fitExactLines([]string{StyleMuted.Render(empty)}, h-2), w, h, true)
		if a.gitGraphBranchPicker {
			view = overlayCentered(view, a.renderGitGraphBranchPicker(w, h), w, h)
		}
		return view
	}

	b := a.gitGraphBoxes()
	list := a.renderGitGraphList(b.listW, b.listH)
	detail := renderGraphScrollPane("COMMIT", a.gitGraphDetailLines(b.detailW-layoutOverhead),
		&a.gitGraphDetailScroll, &a.gitGraphDetailHScroll, b.detailW, b.detailH, a.gitGraphFocus == gitGraphFocusDetail)
	files := renderGraphScrollPane(a.gitGraphFilesTitle(), a.gitGraphFilesLines(),
		&a.gitGraphFilesScroll, &a.gitGraphFilesHScroll, b.filesW, b.filesH, a.gitGraphFocus == gitGraphFocusFiles)

	var view string
	if b.listH == h {
		view = lipgloss.JoinHorizontal(lipgloss.Top, list, lipgloss.JoinVertical(lipgloss.Left, detail, files))
	} else {
		view = lipgloss.JoinVertical(lipgloss.Left, list, lipgloss.JoinHorizontal(lipgloss.Top, detail, files))
	}
	if a.gitGraphBranchPicker {
		view = overlayCentered(view, a.renderGitGraphBranchPicker(w, h), w, h)
	}
	return view
}

func (a *App) renderGitGraphList(width, height int) string {
	inner := maxInt(3, height-2)
	viewport := maxInt(1, inner)
	nodes := a.gitGraphNodes()
	a.gitGraphScroll = ensureVisible(a.gitGraphCursor, a.gitGraphScroll, viewport, len(nodes))
	start := a.gitGraphScroll
	end := minInt(start+viewport, len(nodes))

	// Every node's cells slice is already padded to (maxLane+1)*2 by the
	// layout algorithm, so the graph column lines up across every row —
	// commit or bare connector — with no extra padding needed here.
	lines := make([]string, 0, viewport)
	for i := start; i < end; i++ {
		lines = append(lines, a.renderGitGraphListRow(nodes[i], i == a.gitGraphCursor, width-2))
	}
	commits := 0 // linha que só liga ramos não é commit
	for _, n := range nodes {
		if n.commit != nil {
			commits++
		}
	}
	branch := a.gitGraphBranchRef
	if branch == "" {
		branch = "todas as branches"
	}
	title := panelTitle("COMMITS", fmt.Sprint(commits), branch)
	return panelBox(title, fitExactLines(lines, inner), width, height, a.gitGraphFocus == gitGraphFocusCommits)
}

func (a *App) renderGitGraphListRow(node graphNode, selected bool, width int) string {
	cursor := "  "
	if selected {
		cursor = StyleKey.Render("▌") + " "
	}

	isHead := node.commit != nil && node.commit.IsHead
	graph := renderGraphCells(node.cells, isHead)
	if node.commit == nil {
		return cursor + graph
	}
	c := node.commit

	subjStyle := StyleNormal
	if selected {
		subjStyle = StyleNormal.Bold(true)
	}

	left := graph + " " + graphCommitIcon(c.Subject)
	if badge := renderGitGraphRefBadges(c.Refs); badge != "" {
		left += " " + badge
	}
	left += " " + subjStyle.Render(c.Subject)

	// Sem largura o assunto ganha: autor sai primeiro, depois a data. Os dois
	// continuam no detalhe do commit.
	const hashW = 8
	dateW, authorW := 11, 14
	if width < 90 {
		authorW = 0
	}
	if width < 60 {
		dateW = 0
	}
	// +3: os 2 do prefixo de cursor e 1 do separador antes do autor. Sem isso
	// a linha estourava a caixa em 1 coluna e o hash saía com reticências.
	leftW := maxInt(10, width-(hashW+dateW+authorW+3))
	if lipgloss.Width(left) > leftW {
		left = ansi.Truncate(left, leftW, "…")
	} else {
		left += strings.Repeat(" ", leftW-lipgloss.Width(left))
	}

	// Só o assunto e o hash têm cor: autor e data são apoio.
	row := cursor + left + " " + StyleMuted.Render(padRight(truncate(c.Author, authorW-1), authorW)+padRight(truncate(c.Date, dateW), dateW)) +
		StyleAccent.Render(padRight(c.Short, hashW))
	if selected {
		return onColor(row, ColorSelBg)
	}
	return row
}

// gitGraphDetailLines: a mensagem primeiro, inteira e quebrada na largura; os
// dados que a lista já resume vêm depois.
func (a *App) gitGraphDetailLines(width int) []graphPaneLine {
	node, ok := a.selectedGitGraphNode()
	if !ok {
		return []graphPaneLine{{text: "selecione um commit", style: StyleMuted}}
	}
	c := node.commit
	body := ""
	if a.gitGraphDetailHash == c.Hash {
		_, body, _ = strings.Cut(strings.TrimSpace(a.gitGraphDetailMsg), "\n")
	}
	var lines []graphPaneLine
	for _, l := range wrapCommitBody(c.Subject, width) {
		lines = append(lines, graphPaneLine{text: l, style: StyleNormal.Bold(true)})
	}
	lines = append(lines, graphPaneLine{})
	if body = strings.TrimSpace(body); body != "" {
		for _, l := range wrapCommitBody(body, width) {
			lines = append(lines, graphPaneLine{text: l, style: StyleNormal})
		}
		lines = append(lines, graphPaneLine{})
	}

	fact := func(label, text string, style lipgloss.Style) {
		lines = append(lines, graphPaneLine{prefix: StyleMuted.Render(padRight(label, 8)), text: text, style: style})
	}
	if len(c.Refs) > 0 {
		fact("refs", strings.Join(c.Refs, ", "), lipgloss.NewStyle().Foreground(ColorPink).Bold(true))
	}
	fact("autor", c.Author+" <"+c.AuthorEmail+">", StyleNormal)
	fact("data", c.Date, StyleNormal)
	fact("commit", c.Hash, StyleAccent)
	for i, parent := range c.Parents {
		label := "pai"
		if i > 0 {
			label = ""
		}
		fact(label, shortGitHash(parent), StyleAccent)
	}
	return lines
}

// wrapCommitBody quebra a mensagem na largura. Item de lista já vem quebrado em
// 72 colunas pelo autor: a continuação recuada é juntada antes, senão a quebra
// nova cairia no meio da antiga.
func wrapCommitBody(text string, width int) []string {
	var paras []string
	for _, l := range strings.Split(strings.ReplaceAll(text, "\t", "    "), "\n") {
		l = strings.TrimRight(sanitizeTerminalLine(l), " \r")
		trimmed := strings.TrimLeft(l, " ")
		if n := len(paras); n > 0 && trimmed != "" && trimmed != l && isBullet(paras[n-1]) && !isBullet(l) {
			paras[n-1] += " " + trimmed
			continue
		}
		paras = append(paras, l)
	}
	var out []string
	for _, p := range paras {
		indent := ""
		if isBullet(p) {
			indent = strings.Repeat(" ", len(p)-len(strings.TrimLeft(p, " "))+2)
		}
		for i, l := range strings.Split(ansi.Wrap(p, maxInt(10, width-len(indent)), ""), "\n") {
			if i > 0 {
				l = indent + strings.TrimLeft(l, " ")
			}
			out = append(out, l)
		}
	}
	return out
}

func isBullet(l string) bool {
	l = strings.TrimLeft(l, " ")
	return strings.HasPrefix(l, "- ") || strings.HasPrefix(l, "* ")
}

func (a *App) gitGraphFilesTitle() string {
	title := "ARQUIVOS"
	node, ok := a.selectedGitGraphNode()
	if !ok || a.gitGraphDetailHash != node.commit.Hash {
		return title
	}
	ins, del := 0, 0
	for _, f := range a.gitGraphDetailFiles {
		ins += f.Insertions
		del += f.Deletions
	}
	return fmt.Sprintf("%s · %d · +%d -%d", title, len(a.gitGraphDetailFiles), ins, del)
}

func (a *App) gitGraphFilesLines() []graphPaneLine {
	node, ok := a.selectedGitGraphNode()
	if !ok {
		return []graphPaneLine{{text: "selecione um commit", style: StyleMuted}}
	}
	if a.gitGraphDetailHash != node.commit.Hash {
		return []graphPaneLine{{text: "carregando…", style: StyleMuted}}
	}
	if len(a.gitGraphDetailFiles) == 0 {
		return []graphPaneLine{{text: "(nenhum arquivo)", style: StyleMuted}}
	}
	lines := make([]graphPaneLine, 0, len(a.gitGraphDetailFiles))
	for _, f := range a.gitGraphDetailFiles {
		prefix := StyleHealthy.Render(padLeft(fmt.Sprintf("+%d", f.Insertions), 5)) + " " +
			StyleUnhealthy.Render(padLeft(fmt.Sprintf("-%d", f.Deletions), 5)) + "  "
		// Nome antes da pasta: é ele que identifica, e o corte vem da direita.
		dir, name := path.Split(f.Path)
		lines = append(lines, graphPaneLine{prefix: prefix, text: name, dim: "  " + strings.TrimSuffix(dir, "/"), style: StyleNormal})
	}
	return lines
}
