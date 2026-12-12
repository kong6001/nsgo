package base

import (
	"testing"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

// A link is a pressable too (role link): pointer while enabled, the arrow
// while disabled, an explicit cursor wins. Native targets render Link as a
// plain view — without this it shows the arrow; on the web the UA pointer
// for real <a href> masked the gap.
func TestLinkCursor(t *testing.T) {
	tests := []struct {
		name string
		l    Link
		want core.Cursor
	}{
		{"enabled defaults to pointer", Link{TestID: "lk", Href: "https://example.invalid/x"}, core.CursorPointer},
		{"disabled keeps the arrow", Link{TestID: "lk-off", Href: "https://example.invalid/x", Disabled: func() bool { return true }}, core.CursorAuto},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			app := nsgotest.Start(t, func(*core.Scope) core.Node {
				l := tc.l
				l.Style.Width, l.Style.Height = core.Pt(100), core.Pt(30)
				return l
			}, nsgotest.Environment(core.Environment{OS: core.OSMacOS}))
			if got := app.Animated("id:" + tc.l.TestID).Cursor; got != tc.want {
				t.Fatalf("cursor = %v, want %v", got, tc.want)
			}
		})
	}
}
