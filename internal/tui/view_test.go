package tui

import (
	"context"
	"strings"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"
	"github.com/orionnmm/pulse/internal/metrics"
)

type stubProvider struct{}

func (stubProvider) Collect(context.Context) (*metrics.SystemMetrics, error) {
	return &metrics.SystemMetrics{
		SystemInfo: metrics.SystemInfo{
			Hostname:  "test-host",
			Platform:  "darwin",
			Uptime:    3600,
			Timestamp: time.Now(),
		},
	}, nil
}

func TestSwitcherPopupCenteredAndTransparent(t *testing.T) {
	bm := NewBaseModel(stubProvider{})

	model, _ := bm.Update(tea.WindowSizeMsg{Width: 120, Height: 40})
	bm = model.(BaseModel)
	if bm.width != 120 || bm.height != 40 {
		t.Fatalf("expected BaseModel dimensions 120x40, got %dx%d", bm.width, bm.height)
	}

	model, _ = bm.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'s'}})
	bm = model.(BaseModel)
	if !bm.showSwitcher {
		t.Fatal("expected showSwitcher to be true after pressing 's'")
	}

	modal := bm.renderModal()
	if strings.Contains(modal, "26;27;38") {
		t.Fatalf("expected modal background to be transparent (no #1A1B26 fill), got %q", modal)
	}

	// Render over a full-width patterned background to verify centering and visibility around the modal.
	bgRow := strings.Repeat("AB", 60) // 120 columns
	var bgLines []string
	for range 40 {
		bgLines = append(bgLines, bgRow)
	}
	out := overlayCenter(strings.Join(bgLines, "\n"), modal, bm.width, bm.height)
	lines := strings.Split(out, "\n")
	if len(lines) != 40 {
		t.Fatalf("expected 40 lines, got %d", len(lines))
	}

	modalLineIdx := -1
	for i, line := range lines {
		if strings.Contains(ansi.Strip(line), "Switch Monitor View") {
			modalLineIdx = i
			break
		}
	}
	if modalLineIdx < 10 || modalLineIdx > 30 {
		t.Fatalf("expected modal title near vertical center of 40 lines, got line %d", modalLineIdx)
	}

	stripped := ansi.Strip(lines[modalLineIdx])
	leftBorder := strings.Index(stripped, "│")
	rightBorder := strings.LastIndex(stripped, "│")
	leftCol := ansi.StringWidth(stripped[:leftBorder])
	if leftCol < 30 || leftCol > 40 {
		t.Fatalf("expected modal left border near horizontal center (~35), got col %d in %q", leftCol, stripped)
	}
	if !strings.HasPrefix(stripped, "ABAB") || !strings.HasSuffix(stripped[rightBorder+len("│"):], "ABAB") {
		t.Fatalf("expected background content visible on both sides of modal, got %q", stripped)
	}
}

func TestBaseModelViewWithDashboardAndPopup(t *testing.T) {
	bm := NewBaseModel(stubProvider{})
	model, _ := bm.Update(tea.WindowSizeMsg{Width: 120, Height: 40})
	bm = model.(BaseModel)

	// Load stub metrics through server.Init() command.
	msg := bm.server.Init()()
	model, _ = bm.Update(msg)
	bm = model.(BaseModel)

	model, _ = bm.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'s'}})
	bm = model.(BaseModel)

	view := ansi.Strip(bm.View())
	if !strings.Contains(view, "Switch Monitor View") {
		t.Fatal("expected switcher modal in BaseModel.View()")
	}
	if !strings.Contains(view, "1 Home") || !strings.Contains(view, "CPU") || !strings.Contains(view, "DISK") || !strings.Contains(view, "Upload:") {
		t.Fatalf("expected underlying dashboard content to remain visible around the modal, got:\n%s", view)
	}
}
