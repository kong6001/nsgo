package base

import (
	"testing"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

// A pressable button shows the pointer cursor while enabled and the
// default arrow while disabled, unless the app named a cursor itself
// (Style.Cursor or a StyleFunc that sets one) — the app's explicit pick
// always wins.
func TestButtonCursor(t *testing.T) {
	tests := []struct {
		name string
		b    Button
		want core.Cursor
	}{
		{"enabled defaults to pointer", Button{TestID: "plain"}, core.CursorPointer},
		{"disabled keeps the arrow", Button{TestID: "off", Disabled: func() bool { return true }}, core.CursorAuto},
		{"explicit Style.Cursor wins", Button{TestID: "grab", Style: core.Style{Cursor: core.CursorGrab}}, core.CursorGrab},
		{"StyleFunc-set Cursor wins", Button{TestID: "fn", StyleFunc: func() core.Style { return core.Style{Cursor: core.CursorText} }}, core.CursorText},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			app := nsgotest.Start(t, func(*core.Scope) core.Node {
				b := tc.b
				b.Style.Width, b.Style.Height = core.Pt(100), core.Pt(30) // automation find skips zero-area views
				return b
			}, nsgotest.Environment(core.Environment{OS: core.OSMacOS}))
			if got := app.Animated("id:" + tc.b.TestID).Cursor; got != tc.want {
				t.Fatalf("cursor = %v, want %v", got, tc.want)
			}
		})
	}
}

// A toggle is a pressable too (role button): pointer while enabled, the
// arrow while disabled, an explicit cursor wins.
func TestToggleCursor(t *testing.T) {
	tests := []struct {
		name string
		tg   Toggle
		want core.Cursor
	}{
		{"enabled defaults to pointer", Toggle{TestID: "tg"}, core.CursorPointer},
		{"disabled keeps the arrow", Toggle{TestID: "tg-off", Disabled: func() bool { return true }}, core.CursorAuto},
		{"explicit Style.Cursor wins", Toggle{TestID: "tg-grab", Style: core.Style{Cursor: core.CursorGrab}}, core.CursorGrab},
		{"StyleFunc-set Cursor wins", Toggle{TestID: "tg-fn", StyleFunc: func() core.Style { return core.Style{Cursor: core.CursorText} }}, core.CursorText},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			app := nsgotest.Start(t, func(*core.Scope) core.Node {
				tg := tc.tg
				tg.Style.Width, tg.Style.Height = core.Pt(100), core.Pt(30)
				return tg
			}, nsgotest.Environment(core.Environment{OS: core.OSMacOS}))
			if got := app.Animated("id:" + tc.tg.TestID).Cursor; got != tc.want {
				t.Fatalf("cursor = %v, want %v", got, tc.want)
			}
		})
	}
}
