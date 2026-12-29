package ui

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/devscope/devscope/internal/core"
)

func homeFixture(w, h int) *App {
	git := func(b string, pend core.GitPending) (*core.GitInfo, *core.GitPending) {
		return &core.GitInfo{IsRepo: true, Branch: b}, &pend
	}
	mk := func(name string, st core.ProjectStatus, pend core.GitPending) core.Project {
		g, pd := git("main", pend)
		return core.Project{Name: name, Path: "/dev/" + name, Status: st, Git: g, Pending: pd,
			Framework: core.FrameworkInfo{Name: "Go"}}
	}
	loja := mk("loja-api", core.StatusDegraded, core.GitPending{Changes: 2})
	loja.ContainerCount = 2
	loja.Containers = []core.Container{{Name: "api", State: "running"}, {Name: "loja-api-postgres-1", State: "running", Status: "Up (unhealthy)"}}
	parado := mk("blog", core.StatusStopped, core.GitPending{})
	parado.Containers = []core.Container{{Name: "web", State: "exited"}}
	return &App{width: w, height: h, view: ViewDashboard, store: core.NewStateStore(nil), snapshot: core.Snapshot{Projects: []core.Project{
		mk("auth", core.StatusRunning, core.GitPending{}),
		parado,
		mk("painel-web", core.StatusRunning, core.GitPending{Changes: 5, Ahead: 3}),
		mk("relatorios", core.StatusRunning, core.GitPending{}),
		loja,
		mk("scripts", core.StatusUnknown, core.GitPending{}),
	}}}
}

func press(a *App, keys ...string) {
	named := map[string]tea.KeyType{"enter": tea.KeyEnter, "esc": tea.KeyEsc, "up": tea.KeyUp, "down": tea.KeyDown,
		"left": tea.KeyLeft, "right": tea.KeyRight, " ": tea.KeySpace}
	for _, k := range keys {
		msg := tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(k)}
		if t, ok := named[k]; ok {
			msg = tea.KeyMsg{Type: t}
			if k == " " {
				msg.Runes = []rune(" ")
			}
		}
		a.Update(msg)
	}
}

func TestHomeOrdersByAttention(t *testing.T) {
	a := homeFixture(140, 44)
	var got []string
	for _, p := range a.homeProjects() {
		got = append(got, p.Name)
	}
	// Falha, pendência, no ar, fora do ar. Container parado de projeto parado
	// não é falha: alguém o parou.
	if want := "loja-api painel-web auth relatorios blog scripts"; strings.Join(got, " ") != want {
		t.Fatalf("ordem %v, queria %q", got, want)
	}
	view := stripANSI(a.View())
	for _, want := range []string{"PRECISA DE VOCÊ 2", " postgres-1 unhealthy", "5 alterações, 3 a enviar", "NO AR · 2", "FORA DO AR · 2"} {
		if !strings.Contains(view, want) {
			t.Fatalf("faltou %q:\n%s", want, view)
		}
	}
}

func TestHomeArrowsReachEveryProject(t *testing.T) {
	a := homeFixture(140, 44)
	at := func(want string) {
		t.Helper()
		if got := a.homeProjects()[a.cursor].Name; got != want {
			t.Fatalf("cursor em %s, queria %s", got, want)
		}
	}
	press(a, "right")
	at("painel-web")
	press(a, "down")
	at("auth")
	press(a, "right")
	at("blog")
	press(a, "left", "down")
	at("relatorios")
	press(a, "down", "down", "down")
	at("scripts")
	press(a, "up", "up")
	at("loja-api")

	// A varredura reordena a lista; o cursor continua no mesmo projeto.
	press(a, "down")
	at("auth")
	a.snapshot.Projects[4].Status = core.StatusStopped
	a.snapshot.Projects[4].Pending = &core.GitPending{}
	at2 := a.homeProjects()
	if at2[a.cursor].Name != "auth" {
		t.Fatalf("o cursor pulou para %s", at2[a.cursor].Name)
	}
}

func TestEnterOpensHubOnTheReason(t *testing.T) {
	a := homeFixture(140, 44)
	press(a, "enter")
	if a.view != ViewProject || a.tab != TabOverview || a.hubTab != TabContainers {
		t.Fatalf("view=%v tab=%v hub=%v", a.view, a.tab, a.hubTab)
	}
	press(a, "1")
	if a.hubTab != TabGit {
		t.Fatalf("1 leva a Código, veio %v", a.hubTab)
	}
	press(a, "2", "down", "enter")
	if a.tab != TabContainers {
		t.Fatalf("enter abre o módulo sob o cursor, abriu %v", a.tab)
	}
	press(a, "esc")
	if a.view != ViewProject || a.tab != TabOverview || a.hubTab != TabContainers {
		t.Fatal("esc volta às áreas, com o cursor no módulo de onde saiu")
	}
	press(a, "esc")
	if a.view != ViewDashboard {
		t.Fatal("o segundo esc volta ao início")
	}
}

func TestHubSurvivesEmptyArea(t *testing.T) {
	a := capsApp(map[Tab]bool{TabOverview: true, TabGit: true})
	press(a, "3", "enter")
	if a.tab != TabOverview {
		t.Fatal("área vazia não abre módulo")
	}
	if got := stripANSI(a.View()); !strings.Contains(got, "não usa nada desta área") || !strings.Contains(got, "t mostra Nginx") {
		t.Fatalf("a área vazia diz o que ficou de fora:\n%s", got)
	}
}

func TestJumpFindsProjectAndModule(t *testing.T) {
	for query, want := range map[string]struct {
		name string
		tab  Tab
	}{
		"loja logs":     {"loja-api", TabContainers},
		"painel commit": {"painel-web", TabGit},
		"auth":          {"auth", TabOverview},
	} {
		a := homeFixture(120, 40)
		press(a, append([]string{"/"}, strings.Split(query, "")...)...)
		press(a, "enter")
		if a.selectedProject == nil || a.selectedProject.Name != want.name || a.tab != want.tab {
			t.Errorf("%q abriu %+v em %v", query, a.selectedProject, a.tab)
		}
	}
	a := homeFixture(80, 24)
	press(a, "/", "z", "z", "enter")
	if !a.fuzzyOn || !strings.Contains(stripANSI(a.View()), "nada encontrado") {
		t.Fatal("sem resultado o enter não faz nada e a tela explica")
	}
}

// Todo quadro de todo estado cabe na grade, e dois estados nunca se confundem.
func TestTerminalPixelsStayDistinct(t *testing.T) {
	states := []string{termRun, termBad, termWarn, termGit, termLoad, termOff}
	for f := 0; f < 120; f++ {
		seen := map[string]string{}
		for _, s := range states {
			rows := terminalPixels(s, f)
			for _, r := range rows {
				if len(r) != pixelArtW {
					t.Fatalf("%s quadro %d: linha com %d pixels", s, f, len(r))
				}
			}
			key := strings.Join(rows, "\n")
			if other, dup := seen[key]; dup {
				t.Fatalf("quadro %d: %s e %s iguais", f, s, other)
			}
			seen[key] = s
		}
	}
	for tab := range tabArts {
		for f := 0; f < 40; f++ {
			for _, l := range tabArtFrame(tab, f) {
				if w := lipgloss.Width(l); w != pixelArtW {
					t.Fatalf("%v quadro %d: %d colunas", tab, f, w)
				}
			}
		}
	}
}
