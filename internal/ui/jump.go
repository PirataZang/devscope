package ui

import (
	"sort"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/devscope/devscope/internal/core"
)

// "Ir para": uma busca só para projeto e módulo. "loja logs" abre os
// containers da loja; "painel commit", o Git do painel.

const jumpRows = 8

// jumpWords são outras palavras pelas quais se procura o módulo.
var jumpWords = map[Tab]string{
	TabGit:        "commit push pull branch diff stash merge",
	TabWorktrees:  "worktree",
	TabReleases:   "release tag versão changelog",
	TabActions:    "ci workflow github",
	TabJenkins:    "ci job build",
	TabTasks:      "script make npm rodar",
	TabContainers: "docker logs compose imagem portas",
	TabSwarm:      "docker stack service",
	TabKubernetes: "k8s pod manifest",
	TabNginx:      "domínio rota proxy publicar",
	TabCloudflare: "dns tráfego ssl",
	TabNgrok:      "túnel expor",
	TabCFTunnel:   "cloudflared túnel expor",
	TabAPI:        "http request requisição",
	TabDatabase:   "banco sql tabela query",
}

type jumpHit struct {
	p    core.Project
	tab  Tab // TabOverview: o projeto em si
	rank int
}

func (a *App) openJump() {
	a.fuzzyOn, a.fuzzyInput, a.fuzzyCursor = true, "", 0
}

var jumpFold = strings.NewReplacer("á", "a", "à", "a", "â", "a", "ã", "a", "é", "e", "ê", "e",
	"í", "i", "ó", "o", "ô", "o", "õ", "o", "ú", "u", "ç", "c")

func foldText(s string) string { return jumpFold.Replace(strings.ToLower(s)) }

// jumpHits: cada palavra digitada tem de casar com o projeto ou com o módulo.
// Projeto pelo nome vem antes de módulo, que vem antes de casar só pelo caminho.
func (a *App) jumpHits() []jumpHit {
	projects := filterNestedProjects(sortProjects(a.snapshot.Projects))
	sort.SliceStable(projects, func(i, j int) bool { return homeGroup(projects[i]) < homeGroup(projects[j]) })
	words := strings.Fields(foldText(a.fuzzyInput))
	open := a.currentProject()
	var hits []jumpHit
	for _, p := range projects {
		name := foldText(p.Name)
		full := name + " " + foldText(p.Path+" "+p.Framework.Name+" "+projectBranch(p))
		byName, byAny, named := true, true, false
		for _, w := range words {
			inName := strings.Contains(name, w)
			named = named || inName
			byName = byName && inName
			byAny = byAny && strings.Contains(full, w)
		}
		if byName {
			hits = append(hits, jumpHit{p, TabOverview, 0})
		} else if byAny {
			hits = append(hits, jumpHit{p, TabOverview, 2})
		}
		if len(words) == 0 {
			continue
		}
		for _, t := range AllTabs[1:] {
			// Só o projeto aberto tem sondagem; nos outros, na dúvida, mostra.
			if a.view == ViewProject && open != nil && open.Path == p.Path && !a.tabVisible(t) {
				continue
			}
			if !jumpMatchesTab(words, full, t) {
				continue
			}
			rank := 3
			if named {
				rank = 1
			}
			hits = append(hits, jumpHit{p, t, rank})
		}
	}
	sort.SliceStable(hits, func(i, j int) bool { return hits[i].rank < hits[j].rank })
	return hits[:minInt(len(hits), jumpRows)]
}

func jumpMatchesTab(words []string, project string, t Tab) bool {
	keys := strings.Fields(foldText(t.String() + " " + jumpWords[t]))
	hit := false
	for _, w := range words {
		inTab := false
		for _, k := range keys {
			inTab = inTab || strings.HasPrefix(k, w)
		}
		if !inTab && !strings.Contains(project, w) {
			return false
		}
		hit = hit || inTab
	}
	return hit
}

func (a *App) updateFuzzy(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "esc":
		a.fuzzyOn = false
	case "enter":
		hits := a.jumpHits()
		if a.fuzzyCursor >= len(hits) {
			return a, nil
		}
		a.fuzzyOn = false
		h := hits[a.fuzzyCursor]
		a.closeToolClients()
		if h.tab == TabOverview {
			return a, a.openHub(h.p)
		}
		return a, a.openProject(h.p, h.tab)
	case "up":
		a.fuzzyCursor = maxInt(0, a.fuzzyCursor-1)
	case "down":
		a.fuzzyCursor = maxInt(0, minInt(a.fuzzyCursor+1, len(a.jumpHits())-1))
	case "backspace":
		if r := []rune(a.fuzzyInput); len(r) > 0 {
			a.fuzzyInput = string(r[:len(r)-1])
		}
		a.fuzzyCursor = 0
	default:
		if (msg.Type == tea.KeyRunes || msg.Type == tea.KeySpace) && !msg.Alt {
			a.fuzzyInput += string(msg.Runes)
			a.fuzzyCursor = 0
		}
	}
	return a, nil
}

func (a *App) renderJump(background string) string {
	width := minInt(76, maxInt(36, a.width-4))
	inner := width - layoutOverhead
	lines := []string{StyleKey.Render("/ ") + StyleNormal.Render(a.fuzzyInput) + StyleKey.Render("█"), rule(inner)}
	hits := a.jumpHits()
	for i, h := range hits {
		label, detail := h.p.Name, projectStatusWord(h.p.Status)
		if r, ok := projectReason(h.p); ok {
			detail = r.text
		}
		if h.tab != TabOverview {
			label += " → " + h.tab.String()
			detail = tabSummary(&h.p, h.tab)
		}
		nameW := inner * 6 / 10
		row := " " + padRight(truncate(label, nameW), nameW) + " " + truncate(detail, inner-nameW-3)
		if i == a.fuzzyCursor {
			row = StyleSelected.Render(padRightVisible(row, inner))
		}
		lines = append(lines, row)
	}
	if len(hits) == 0 {
		lines = append(lines, " "+StyleMuted.Render("nada encontrado, apague uma palavra"))
	}
	lines = append(fitExactLines(lines, jumpRows+2), fitKeybinds(inner,
		[2]string{"↑↓", "escolher"}, [2]string{"enter", "abrir"}, [2]string{"esc", "fechar"}))
	popup := panelBox("IR PARA", insetLines(lines), width, len(lines)+2, true)
	return overlayCentered(background, popup, a.width, a.height)
}
