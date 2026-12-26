package builtin

import (
	"context"
	"net"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"

	"github.com/avestura/zagros/internal/core"
)

type system struct {
	base
	cmds []sysCmd
}

type sysCmd struct {
	key, title, sub string
	act             core.Action
	confirm         bool
}

func runCmd(name string, args ...string) core.Action {
	return core.Action{Kind: "func", Func: func() error {
		c := exec.Command(name, args...)
		hideCmd(c)
		return c.Run()
	}}
}

func newSystem() *system {
	s := &system{base: base{"system"}}
	s.cmds = []sysCmd{
		{"lock", "Lock", "Lock this PC", runCmd("rundll32.exe", "user32.dll,LockWorkStation"), false},
		{"sleep", "Sleep", "Suspend to RAM", runCmd("rundll32.exe", "powrprof.dll,SetSuspendState", "0,1,0"), false},
		{"hibernate", "Hibernate", "Suspend to disk", runCmd("shutdown", "/h"), true},
		{"shutdown", "Shut down", "Power off this PC", runCmd("shutdown", "/s", "/t", "0"), true},
		{"restart reboot", "Restart", "Reboot this PC", runCmd("shutdown", "/r", "/t", "0"), true},
		{"sign out log off logoff", "Sign out", "End the current session", runCmd("shutdown", "/l"), true},
		{"empty recycle bin trash", "Empty Recycle Bin", "Permanently delete trashed files",
			runCmd("powershell.exe", "-NoProfile", "-Command", "Clear-RecycleBin -Force -ErrorAction SilentlyContinue"), true},
		{"settings", "Settings", "Open Windows Settings", core.Action{Kind: "open", Target: "ms-settings:"}, false},
		{"dark mode light mode theme toggle", "Toggle dark mode", "Switch Windows between light and dark",
			core.Action{Kind: "func", Func: toggleDarkMode}, false},
		{"flush dns", "Flush DNS cache", "ipconfig /flushdns", runCmd("ipconfig", "/flushdns"), false},
	}
	return s
}

// Resolve a fixed list of Windows Run commands once. Some consoles are
// available only on certain editions of Windows.
var systemTools = sync.OnceValue(func() []core.Item {
	var items []core.Item
	for _, tool := range []struct{ id, file, label string }{
		{"winver", "winver.exe", "About Windows (version and build)"},
		{"msinfo32", "msinfo32.exe", "System Information"},
		{"msconfig", "msconfig.exe", "System Configuration"},
		{"dxdiag", "dxdiag.exe", "DirectX Diagnostic Tool"},
		{"regedit", "regedit.exe", "Registry Editor"},
		{"task", "taskmgr.exe", "Task Manager"},
		{"control", "control.exe", "Control Panel"},
		{"cmd", "cmd.exe", "Command Prompt"},
		{"powershell", "WindowsPowerShell/v1.0/powershell.exe", "Windows PowerShell"},
		{"explorer", "explorer.exe", "File Explorer"},
		{"notepad", "notepad.exe", "Notepad"},
		{"calc", "calc.exe", "Calculator"},
		{"mstsc", "mstsc.exe", "Remote Desktop Connection"},
		{"resmon", "resmon.exe", "Resource Monitor"},
		{"perfmon", "perfmon.exe", "Performance Monitor"},
		{"cleanmgr", "cleanmgr.exe", "Disk Cleanup"},
		{"optionalfeatures", "optionalfeatures.exe", "Turn Windows features on or off"},
		{"netplwiz", "netplwiz.exe", "User Accounts"},
		{"charmap", "charmap.exe", "Character Map"},
		{"osk", "osk.exe", "On-Screen Keyboard"},
		{"magnify", "magnify.exe", "Magnifier"},
		{"mmc", "mmc.exe", "Microsoft Management Console"},
		{"services", "services.msc", "Services"},
		{"device", "devmgmt.msc", "Device Manager"},
		{"diskmgmt", "diskmgmt.msc", "Disk Management"},
		{"compmgmt", "compmgmt.msc", "Computer Management"},
		{"eventvwr", "eventvwr.msc", "Event Viewer"},
		{"taskschd", "taskschd.msc", "Task Scheduler"},
		{"gpedit", "gpedit.msc", "Local Group Policy Editor"},
		{"secpol", "secpol.msc", "Local Security Policy"},
		{"lusrmgr", "lusrmgr.msc", "Local Users and Groups"},
		{"certmgr", "certmgr.msc", "User Certificates"},
		{"wf", "wf.msc", "Windows Defender Firewall with Advanced Security"},
		{"appwiz", "appwiz.cpl", "Programs and Features"},
		{"ncpa", "ncpa.cpl", "Network Connections"},
		{"sysdm", "sysdm.cpl", "System Properties"},
		{"mmsys", "mmsys.cpl", "Sound"},
		{"powercfg", "powercfg.cpl", "Power Options"},
		{"timedate", "timedate.cpl", "Date and Time"},
		{"firewall", "firewall.cpl", "Windows Defender Firewall"},
		{"inetcpl", "inetcpl.cpl", "Internet Properties"},
		{"intl", "intl.cpl", "Region"},
		{"main", "main.cpl", "Mouse Properties"},
	} {
		path := systemToolPath(tool.file)
		if path == "" {
			continue
		}
		kind := "open"
		if filepath.Ext(tool.file) == ".exe" {
			kind = "run"
		}
		items = append(items, core.Item{
			ID: "system:" + tool.id, Title: filepath.Base(tool.file), Subtitle: tool.label,
			Category: "System", Icon: path, Action: core.Action{Kind: kind, Target: path},
		})
	}
	return items
})

func (s *system) Ranked() bool       { return false }
func (s *system) Keywords() []string { return []string{"ip"} }

func (s *system) Query(ctx context.Context, q string) []core.Item {
	q = strings.TrimSpace(q)
	if q == "" {
		return nil
	}
	if _, _, ok := trigger(q, "ip"); ok {
		return localIPItems()
	}
	if len(q) < 2 {
		return nil
	}
	var out []core.Item
	for _, c := range s.cmds {
		if !subseq(q, c.title) && !subseq(q, c.key) {
			continue
		}
		it := core.Item{
			ID: "system:" + strings.Fields(c.key)[0], Title: c.title, Subtitle: c.sub, Category: "System", Action: c.act,
		}
		if c.confirm {
			a := it.Action
			a.Extra = map[string]string{"confirm": "1"}
			it.Action = a
		}
		out = append(out, it)
	}
	// The catalog scores titles. Put the matching name first and keep the
	// other name visible, with the same ID and action either way.
	lower := strings.ToLower(q)
	for _, it := range systemTools() {
		name, _, _ := strings.Cut(it.Title, ".")
		if lower == name || lower == it.Title {
			return []core.Item{it}
		}
		if !strings.HasPrefix(it.Title, lower) {
			if !subseq(lower, it.Subtitle) {
				continue
			}
			it.Title, it.Subtitle = it.Subtitle, it.Title
		}
		out = append(out, it)
	}
	return out
}

func localIPItems() []core.Item {
	var out []core.Item
	ifs, err := net.Interfaces()
	if err != nil {
		return nil
	}
	for _, ifc := range ifs {
		if ifc.Flags&net.FlagUp == 0 || ifc.Flags&net.FlagLoopback != 0 {
			continue
		}
		addrs, _ := ifc.Addrs()
		for _, a := range addrs {
			ipn, ok := a.(*net.IPNet)
			if !ok || ipn.IP.IsLinkLocalUnicast() {
				continue
			}
			ip := ipn.IP.String()
			out = append(out, core.Item{
				ID: "system:ip:" + ifc.Name + ":" + ip, Title: ip, Subtitle: ifc.Name, Category: "Network",
				Action: copyAction(ip),
			})
		}
	}
	if len(out) == 0 {
		return []core.Item{hint("system", "ip", "No active network address", "")}
	}
	return out
}
