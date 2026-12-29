package ui

import (
	"strings"
	"testing"

	"github.com/charmbracelet/lipgloss"
	"github.com/devscope/devscope/internal/core"
)

// A view taller/wider than the terminal wraps and scrolls the top of the UI
// off screen (VS Code split terminals). Every tab must fit the box exactly.
func TestViewFitsSmallTerminal(t *testing.T) {
	project := core.Project{
		Path: "/tmp/repo", Name: "repo",
		Git: &core.GitInfo{
			IsRepo: true, Branch: "DES-2875", Ahead: 1, Modified: 2, Staged: 1, Untracked: 1, StashCount: 1,
			Files:    []core.GitFileStatus{{Path: "app.go", Staging: " ", Worktree: "M"}},
			Branches: []core.GitBranch{{Name: "DES-2875", Current: true}, {Name: "DES-2850"}},
			Commits:  []core.GitCommit{{Hash: "7d6fb1", Message: "refactor", Date: "2h"}},
			Stashes:  []core.GitStash{{Ref: "stash@{0}", Message: "wip"}},
			Remotes:  []core.GitRemote{{Name: "origin", URL: "git@github.com:o/r.git"}},
		},
	}
	for _, sz := range [][2]int{{100, 20}, {80, 24}, {60, 15}, {120, 30}} {
		for _, view := range []View{ViewDashboard, ViewProject} {
			for _, tab := range AllTabs {
				a := &App{
					width: sz[0], height: sz[1], view: view, tab: tab,
					gitSubview: gitSubviewMain, gitFocus: gitFocusBranches, gitViewBranch: "DES-2875",
					gitBranches: project.Git.Branches, gitBranchCommits: project.Git.Commits,
					selectedProject: &project,
					snapshot:        core.Snapshot{Projects: []core.Project{project}},
				}
				out := a.View()
				if w, h := lipgloss.Width(out), lipgloss.Height(out); w != sz[0] || h != sz[1] {
					t.Errorf("%dx%d view=%d tab=%s rendered %dx%d", sz[0], sz[1], view, tab, w, h)
				}
			}
		}
	}
}

// O módulo ativo continua na faixa quando a lista não cabe na largura.
func TestHeaderKeepsActiveTabVisible(t *testing.T) {
	for _, sz := range responsiveSizes {
		for _, all := range []bool{false, true} {
			for _, tab := range AllTabs {
				a := responsiveApp(sz[0], sz[1])
				a.view, a.tab, a.showAllModules, a.overviewDetail = ViewProject, tab, all, true
				head := a.renderProjectHeader()
				if got := lipgloss.Height(head); got != a.headerHeight() {
					t.Fatalf("%v %v: %d linhas, a conta diz %d", sz, tab, got, a.headerHeight())
				}
				if lipgloss.Width(head) > sz[0] {
					t.Fatalf("%v %v: passa da largura:\n%s", sz, tab, stripANSI(head))
				}
				if !strings.Contains(stripANSI(head), tabGlyph(tab)+" "+tab.String()) {
					t.Fatalf("%v %v: o módulo ativo sumiu:\n%s", sz, tab, stripANSI(head))
				}
			}
		}
	}
}

// O clique no log de comandos do Git conta a partir do topo do terminal: a
// posição guardada tem de cair na moldura do log, com o cabeçalho por cima.
func TestGitCommandLogClickOriginMatchesScreen(t *testing.T) {
	for _, sz := range responsiveSizes {
		a := responsiveApp(sz[0], sz[1])
		a.view, a.tab, a.gitDrawer = ViewProject, TabGit, gitDrawerLog
		lines := strings.Split(stripANSI(a.View()), "\n")
		if y := a.gitCmdLogRelY; y < 0 || y >= len(lines) || !strings.Contains(lines[y], "LOG") {
			t.Fatalf("%v: o log não começa na linha %d:\n%s", sz, y, strings.Join(lines, "\n"))
		}
	}
}
