package builtin

import (
	"context"
	"path/filepath"
	"strings"
	"testing"

	"github.com/avestura/zagros/internal/core"
)

func TestSystemCommandsInCatalog(t *testing.T) {
	cat := core.NewCatalog(nil)
	cat.Register(newSystem())
	for _, tc := range []struct{ query, id, file, kind string }{
		{"winver", "winver", "winver.exe", "run"},
		{"  WiNvEr.ExE ", "winver", "winver.exe", "run"},
		{"winv", "winver", "winver.exe", "run"},
		{"about windows", "winver", "winver.exe", "run"},
		{"windows version", "winver", "winver.exe", "run"},
		{"msconfig", "msconfig", "msconfig.exe", "run"},
		{"regedit", "regedit", "regedit.exe", "run"},
		{"taskmgr.exe", "task", "taskmgr.exe", "run"},
		{"task manager", "task", "taskmgr.exe", "run"},
		{"control", "control", "control.exe", "run"},
		{"devmgmt", "device", "devmgmt.msc", "open"},
		{"Device Manager", "device", "devmgmt.msc", "open"},
		{"services.msc", "services", "services.msc", "open"},
		{"diskmgmt.msc", "diskmgmt", "diskmgmt.msc", "open"},
		{"appwiz.cpl", "appwiz", "appwiz.cpl", "open"},
	} {
		items := cat.Query(context.Background(), tc.query)
		if len(items) == 0 || items[0].ID != "system:"+tc.id {
			t.Errorf("%q: want system:%s first, got %+v", tc.query, tc.id, items)
			continue
		}
		it := items[0]
		if it.Action.Kind != tc.kind || filepath.Base(it.Action.Target) != tc.file || len(it.Action.Args) != 0 {
			t.Errorf("%q: wrong launch action %+v", tc.query, it.Action)
		}
		if !strings.Contains(it.Title+" "+it.Subtitle, tc.file) {
			t.Errorf("%q: command missing from %q / %q", tc.query, it.Title, it.Subtitle)
		}
	}
}

func TestExactSystemCommands(t *testing.T) {
	s := newSystem()
	seen := map[string]bool{}
	for _, tool := range systemTools() {
		if seen[tool.ID] {
			t.Errorf("duplicate command ID %s", tool.ID)
		}
		seen[tool.ID] = true
		file := filepath.Base(tool.Action.Target)
		for _, q := range []string{file, strings.TrimSuffix(file, filepath.Ext(file))} {
			if items := s.Query(context.Background(), q); len(items) != 1 || items[0].ID != tool.ID {
				t.Errorf("%q: expected only %s, got %+v", q, tool.ID, items)
			}
		}
	}
}

func TestSystemCommandsIgnoreArbitraryInput(t *testing.T) {
	s := newSystem()
	for _, q := range []string{"", "w", "1000000", "unknown.exe", "winver /?", "cmd /c echo hello", "winver & calc"} {
		if items := s.Query(context.Background(), q); len(items) != 0 {
			t.Errorf("%q should not offer a command: %+v", q, items)
		}
	}
}
