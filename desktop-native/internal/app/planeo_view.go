//go:build !js

package app

import (
	"fmt"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/yetone/alma/desktop-native/internal/theme"
)

var (
	plInk      = ui.Hex("#182130")
	plMuted    = ui.Hex("#667387")
	plLine     = ui.Hex("#E0E5EB")
	plWhite    = ui.Hex("#FFFFFF")
	plWash     = ui.Hex("#F5F7FA")
	plRail     = ui.Hex("#172032")
	plBlue     = ui.Hex("#3857D9")
	plMint     = ui.Hex("#087D72")
	plGold     = ui.Hex("#AD5F16")
	plPurple   = ui.Hex("#7750B8")
	plSoft     = ui.Hex("#B2BFD2")
	plBright   = ui.Hex("#69E3BE")
	plLogo     = lucideStroke(`<path d="M4 18V6l8-4 8 4-8 4-8-4M4 12l8 4 8-4M12 10v12"/>`, "2.4")
	plGrid     = lucide(`<rect x="3" y="3" width="18" height="18" rx="3"/><path d="M9 8v8M15 8v4"/>`)
	plCrewIcon = lucide(`<circle cx="9" cy="8" r="4"/><path d="M2 21v-2a5 5 0 0 1 5-5h4a5 5 0 0 1 5 5v2M16 4a4 4 0 0 1 0 8M19 15q3 1 3 6"/>`)
	plPr       = lucide(`<circle cx="6" cy="5" r="2.5"/><circle cx="6" cy="19" r="2.5"/><circle cx="18" cy="19" r="2.5"/><path d="M6 8v8m12 0V9q0-4-4-4h-2m3-3-3 3 3 3"/>`)
	plShield   = lucide(`<path d="m12 2 8 3v6q0 7-8 11-8-4-8-11V5zM8 12l3 3 5-6"/>`)
	plShell    = lucide(`<path d="m4 6 6 6-6 6m8 0h8"/>`)
	plMem      = lucide(`<ellipse cx="12" cy="5" rx="8" ry="3"/><path d="M4 5v14a8 3 0 0 0 16 0V5M4 12a8 3 0 0 0 16 0"/>`)
	plPhone    = lucide(`<path d="m5 3 3 1 2 5-2 2q2 4 6 6l2-3 5 2v4c0 4-10 1-15-5S1 2 5 3Z"/>`)
	plVideo    = lucide(`<rect x="2" y="5" width="13" height="14" rx="3"/><path d="m15 10 7-4v12l-7-4Z"/>`)
	plBox      = lucide(`<rect x="2" y="4" width="20" height="14" rx="2"/><path d="M7 22h10M12 18v4M6 8h3"/>`)
	plNote     = lucide(`<rect x="5" y="3" width="14" height="18" rx="2"/><path d="M9 8h6M9 12h6M9 16h4"/>`)
	plLink     = lucide(`<circle cx="5" cy="5" r="3"/><circle cx="19" cy="12" r="3"/><circle cx="5" cy="19" r="3"/><path d="m8 6 8 5m-8 7 8-5"/>`)
	plMic      = lucide(`<rect x="9" y="2" width="6" height="13" rx="3"/><path d="M5 10a7 7 0 0 0 14 0M12 18v4"/>`)
)
var plPages = []string{"Board", "Work plan", "Pull requests", "Legion", "Workspaces", "Rekorda", "Security", "Receipts", "Skills & MCP", "Routes", "Mission"}
var plIcons = []*ui.SVG{plGrid, plLink, plPr, plCrewIcon, plBox, plMem, plShield, plNote, icWrench, icSettings, lgITarget}

func plText(c *ui.Context, s string, n float32, weight int, fg ui.Color) ui.Element {
	return ui.Text(c, s).FontSize(n).FontWeight(weight).LineHeight(1.34).TextColor(fg).MinWidth(0)
}
func plSingle(c *ui.Context, s string, n float32, w int, fg ui.Color) ui.Element {
	return plText(c, s, n, w, fg).SingleLine().Ellipsis("…")
}
func plIcon(c *ui.Context, svg *ui.SVG, fg ui.Color, n float32) {
	if svg != nil {
		ui.Icon(c, svg).Size(n, n).TextColor(fg).Shrink(0)
	}
}
func plDot(c *ui.Context, fg ui.Color) { ui.Box(c).Size(7, 7).Radius(5).Background(fg).Shrink(0) }
func plHR(c *ui.Context)               { ui.Box(c).FillWidth().Height(1).Background(plLine).Shrink(0) }
func plLabel(c *ui.Context, s string)  { plSingle(c, strings.ToUpper(s), 10.5, 650, plMuted) }
func plTag(c *ui.Context, s string, color ui.Color) {
	ui.Row(c).Height(23).AlignItems(ui.Center).Shrink(0).PaddingX(8).Background(color.Alpha(.095)).Radius(6).Children(func() { plSingle(c, s, 11.5, 600, color) })
}
func plButton(c *ui.Context, s string, icon *ui.SVG, hue ui.Color, filled bool) bool {
	b := ui.ButtonBase(c).Height(31).Shrink(0).PaddingX(10).Gap(6).Radius(7).AlignItems(ui.Center).Label(s)
	bg := hue.Alpha(.075)
	fg := hue
	if filled {
		bg = hue
		fg = plWhite
	}
	if b.Hovered() {
		if filled {
			bg = hue.Alpha(.84)
		} else {
			bg = hue.Alpha(.16)
		}
	}
	b.Background(bg).Children(func() { plIcon(c, icon, fg, 14); plSingle(c, s, 12, 600, fg) })
	return b.Clicked()
}
func plColor(k string) ui.Color {
	switch k {
	case "de":
		return plBlue
	case "principal":
		return plPurple
	case "docker":
		return plGold
	case "k8s":
		return plMint
	case "github":
		return ui.Hex("#475572")
	}
	return plInk
}
func plBadge(c *ui.Context, owner string) {
	_, key, _ := strings.Cut(owner, "-")
	id := map[string]string{"de": "DE", "principal": "PE", "k8s": "K8", "github": "GH", "docker": "DK", "cto": "CT"}[key]
	ui.Row(c).Size(27, 27).Radius(9).Shrink(0).Background(plColor(key).Alpha(.115)).AlignItems(ui.Center).Justify(ui.Center).Children(func() { plText(c, id, 11, 650, plColor(key)) })
}
func plPanel(c *ui.Context) ui.Element {
	return ui.Column(c).FillWidth().Radius(11).Border(1, plLine).Background(plWhite).Padding(16).Gap(9).Shrink(0)
}
func (d *plDesk) view(c *ui.Context) {
	d.drain()
	if time.Since(d.last) > time.Second && !d.reading {
		d.poll("")
	}
	c.After(250 * time.Millisecond)
	width, h := c.Size()
	ui.Column(c).Fill().Background(plWash).Children(func() {
		d.top(c, width)
		ui.Row(c).FillWidth().Grow(1).MinHeight(0).Children(func() {
			d.rail(c, width)
			ui.Column(c).Grow(1).Basis(0).MinWidth(0).FillHeight().Clip().Children(func() {
				if !d.expand {
					d.heading(c, width)
					ui.Scroll(c.Key("pl-scroll-" + d.page + d.ticket())).Grow(1).MinHeight(0).FillWidth().Children(func() {
						ui.Column(c).FillWidth().Padding(0, 20, 18, 20).Gap(12).Children(func() { d.body(c) })
					})
				}
				d.shell(c, h)
			})
			if d.chat {
				d.assistant(c, width)
			}
		})
	})
}
func (d *plDesk) top(c *ui.Context, w float32) {
	ui.Row(c).FillWidth().Height(56).PaddingX(20).Background(plWhite).Border(1, plLine).BorderWidth(0, 0, 1, 0).AlignItems(ui.Center).Gap(11).Shrink(0).Children(func() {
		ui.Row(c).Size(29, 29).Radius(9).Background(plBlue).AlignItems(ui.Center).Justify(ui.Center).Children(func() { plIcon(c, plLogo, plWhite, 21) })
		plText(c, "Planeo", 19, 700, plInk)
		plText(c, "/", 16, 400, plSoft)
		if plButton(c, "planeo.dev", plCrewIcon, plInk, false) {
			d.openPage("Mission")
		}
		plIcon(c, icChevR, plMuted, 13)
		plSingle(c, d.team().Squad.Name, 13, 600, plInk)
		if w > 1140 {
			plTag(c, d.ticket(), plBlue)
		}
		ui.Spacer(c)
		if w > 1190 {
			plDot(c, plMint)
			plSingle(c, "Local pilot", 12, 500, plMuted)
		}
		count := 0
		for _, team := range d.Crews {
			for _, card := range team.Cards {
				if d.column(card) == "review" {
					count++
				}
			}
		}
		if plButton(c, fmt.Sprintf("%d in review", count), plPr, plGold, false) {
			d.openPage("Mission")
		}
		label := "Show brief"
		if d.chat {
			label = "Hide brief"
		}
		if plButton(c, label, icPanelLeft, plInk, false) {
			d.chat = !d.chat
		}
	})
}
func (d *plDesk) rail(c *ui.Context, w float32) {
	width := float32(208)
	if w < 1250 {
		width = 173
	}
	ui.Column(c).Width(width).FillHeight().Background(plRail).Padding(18, 11).Gap(3).Shrink(0).Children(func() {
		label := func(s string) { plSingle(c, s, 10.5, 650, ui.Hex("#8E9FB7")).Margin(8, 11, 6, 11) }
		label("CREWS")
		for i, team := range d.Crews {
			b := ui.ButtonBase(c.Key(team.Prefix)).Height(37).FillWidth().Radius(8).PaddingX(10).Gap(9).AlignItems(ui.Center).Label(team.Squad.Name)
			if d.crew == i {
				b.Background(ui.Hex("#313F58"))
			} else if b.Hovered() {
				b.Background(plWhite.Alpha(.08))
			}
			b.Children(func() {
				col := plBright
				if i == 1 {
					col = ui.Hex("#D4B5FF")
				}
				plDot(c, col)
				plSingle(c, team.Squad.Name, 12.5, 550, plWhite).Grow(1)
				if i == d.crew {
					plIcon(c, icChevR, plSoft, 13)
				}
			})
			if b.Clicked() {
				d.selectCrew(i)
			}
		}
		for i, name := range plPages {
			if i == 0 {
				label("WORKSPACE")
			}
			if i == 5 {
				label("INTELLIGENCE")
			}
			if i == 10 {
				label("ORGANIZATION")
			}
			color := plSoft
			b := ui.ButtonBase(c.Key("nav" + name)).Label(name).FillWidth().Height(34).Gap(11).AlignItems(ui.Center).Radius(7).PaddingX(11)
			if d.page == name {
				color = plWhite
				b.Background(ui.Hex("#354DB4"))
			} else if b.Hovered() {
				b.Background(plWhite.Alpha(.075))
			}
			b.Children(func() {
				plIcon(c, plIcons[i], color, 16)
				plSingle(c, name, 13, 520, color).Grow(1)
				if name == "Board" || name == "Legion" {
					plSingle(c, map[bool]string{true: "6", false: "5"}[name == "Board"], 11, 550, plSoft)
				}
			})
			if b.Clicked() {
				d.openPage(name)
			}
		}
		ui.Spacer(c)
		plSingle(c, "ALMA   /   HERDR", 10.5, 650, plSoft).MarginX(11)
	})
}
func (d *plDesk) heading(c *ui.Context, w float32) {
	ui.Row(c).FillWidth().Shrink(0).Padding(21, 21, 17, 21).Gap(9).AlignItems(ui.Center).Children(func() {
		title := d.page
		sub := d.ticket() + "   /   " + d.team().Repos[0]
		if d.page == "Board" {
			title = "Release readiness"
			if d.crew == 1 {
				title = "Checkout rollout"
			}
		}
		if d.page == "Mission" {
			title = "Organization overview"
			sub = "planeo.dev   /   Virtual CTO"
		}
		ui.Column(c).Gap(3).Grow(1).MinWidth(0).Children(func() {
			plSingle(c, title, 22, 670, plInk)
			plSingle(c, sub, 12, 450, plMuted)
		})
		if d.page != "Mission" {
			if plButton(c, d.method(), plLink, plBlue, false) {
				d.openPage("Work plan")
			}
			if w > 1180 || !d.chat {
				if plButton(c, "Review", lgIPlay, plBlue, true) {
					d.openPage("Work plan")
					d.modal = "run"
				}
			}
		}
	})
}
func (d *plDesk) shell(c *ui.Context, h float32) {
	key := d.target()
	pane := ui.Column(c.Key("pl-shell")).FillWidth().Background(ui.Hex("#101826")).Clip().Shrink(0)
	if d.expand {
		pane.Grow(1)
	} else {
		pane.Height(min(float32(255), h*.272))
	}
	pane.Children(func() {
		ui.Row(c).Height(40).Shrink(0).PaddingX(16).Gap(9).AlignItems(ui.Center).FillWidth().Background(ui.Hex("#202B3C")).Children(func() {
			plIcon(c, plShell, plBright, 16)
			plSingle(c, key, 13, 600, plWhite)
			if !d.agent {
				plSingle(c, d.Seats[d.seat].Address, 11, 550, plSoft)
			}
			ui.Spacer(c)
			if !d.agent && plButton(c, "git status", nil, plSoft, false) {
				d.cmd = "git status -sb"
				d.pending = ""
			}
			label := "Agent"
			if d.agent {
				label = "Shell"
			}
			if plButton(c, label, nil, plBright, false) {
				d.agent = !d.agent
				d.resetShell()
			}
			title := "Expand"
			if d.expand {
				title = "Restore"
			}
			if plButton(c, title, nil, plSoft, false) {
				d.expand = !d.expand
			}
		})
		ui.Column(c).Grow(1).MinHeight(0).FillWidth().Clip().Padding(10, 17, 4, 17).Children(func() {
			text := d.screen
			if text == "" {
				text = "Reading Herdr…"
			}
			lines := strings.Split(text, "\n")
			count := max(3, int((h*.272-104)/17))
			if d.expand {
				count = int((h - 174) / 17)
			}
			if len(lines) > count {
				lines = lines[len(lines)-count:]
			}
			for _, s := range lines {
				col := ui.Hex("#D0DCEB")
				if strings.HasPrefix(s, "##") || strings.HasPrefix(s, key) {
					col = plBright
				}
				plSingle(c, s, 12, 450, col).Font(theme.FontMono).Selectable()
			}
		})
		ui.Row(c).Height(46).FillWidth().PaddingX(14).Gap(8).Shrink(0).AlignItems(ui.Center).Children(func() {
			if d.pending != "" {
				plSingle(c, "Send to "+key+"  /  "+d.pending, 12, 500, plWhite).Grow(1)
				if plButton(c, "Cancel", nil, plSoft, false) {
					d.pending = ""
				}
				if plButton(c, "Confirm", nil, plBright, false) {
					d.poll(d.pending)
					d.pending = ""
					d.cmd = ""
				}
			} else {
				placeholder := "Type a command for " + key
				if d.agent {
					placeholder = "Send a message to " + key
				}
				if d.msg != "" {
					placeholder = d.msg
				}
				plIcon(c, icChevR, plBright, 14)
				input := ui.TextInput(c.Key("cmd-"+key), &d.cmd).Placeholder(placeholder).PlaceholderColor(plSoft).Grow(1).MinWidth(0).Height(31).Radius(5).Background(plWhite.Alpha(.06)).TextColor(plWhite).Font(theme.FontMono).FontSize(12).PaddingX(8)
				clicked := plButton(c, "Send", icArrowUp, plBright, false)
				if (input.Submitted() || clicked) && strings.TrimSpace(d.cmd) != "" {
					d.pending = d.cmd
				}
			}
		})
	})
}
