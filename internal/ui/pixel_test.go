package ui

import (
	"strings"
	"testing"

	"github.com/charmbracelet/lipgloss"
	"github.com/devscope/devscope/internal/core"
)

func TestPixelArtsAreWholeAndInked(t *testing.T) {
	for _, tab := range append(append([]Tab{}, AllTabs...), TabJSON, TabJWT, TabLogs) {
		art, ok := tabArts[tab]
		if !ok {
			t.Errorf("%v não tem ilustração", tab)
		}
		for y, row := range art {
			if len(row) != pixelArtW {
				t.Errorf("%v linha %d tem %d pixels: %q", tab, y, len(row), row)
			}
			for i := 0; i < len(row); i++ {
				if _, ok := inkFor(row[i], ColorAccent); !ok && row[i] != '.' {
					t.Errorf("%v linha %d: pixel %q sem tinta", tab, y, row[i])
				}
			}
		}
		got := tabArt(tab)
		if len(got) != pixelArtH {
			t.Errorf("%v rendeu %d linhas", tab, len(got))
		}
	}
}

func TestStackBadgeIsAlwaysTheSameSize(t *testing.T) {
	for _, name := range []string{"", "Go", "Laravel", "Vue", "Node.js", "NestJS", "Next.js", "Maven", "Docker", "WWW", "日本"} {
		got := stackBadge(core.Project{Framework: core.FrameworkInfo{Name: name}})
		if len(got) != pixelArtH {
			t.Fatalf("%q: %d linhas", name, len(got))
		}
		for _, l := range got {
			if lipgloss.Width(l) != pixelArtW {
				t.Fatalf("%q: linha de %d colunas", name, lipgloss.Width(l))
			}
		}
	}
	if w := lipgloss.Width(renderLogo()[0]); w != 40 {
		t.Fatalf("logo mede %d", w)
	}
}

func TestMixColorEndpoints(t *testing.T) {
	a, b := lipgloss.Color("#102030"), lipgloss.Color("#FFFFFF")
	if mixColor(a, b, 0) != a || mixColor(a, b, 1) != b || mixColor("nada", b, .5) != "nada" {
		t.Fatal("as pontas do degradê têm de ser as cores dadas")
	}
}

func TestCommandBarFillsEveryLine(t *testing.T) {
	bar := commandBar(40, StyleKey.Render("a")+" um\n"+strings.Repeat("z", 90))
	for _, l := range strings.Split(bar, "\n") {
		if lipgloss.Width(l) != 40 {
			t.Fatalf("linha de %d colunas: %q", lipgloss.Width(l), l)
		}
	}
}
