//go:build !js

package app

import (
	"github.com/egoist/mygo/ui"
	"net/url"
	"os"
	"strings"
)

// The participant URL is a bearer capability. Never persist it in pilot data.
func plMeeting(raw string) string {
	u, err := url.Parse(raw)
	if err != nil || u.Scheme != "https" || u.User != nil || u.Host != "tavus.daily.co" || u.Fragment != "" || len(u.Path) < 2 || strings.ContainsAny(u.Path[1:], "/\\") || u.RawPath != "" {
		return ""
	}
	return u.String()
}

func (d *plDesk) assistant(c *ui.Context, w float32) {
	width := float32(322)
	if w < 1290 {
		width = 270
	}
	team := d.team()
	id := team.Prefix + "-de"
	title := "Distinguished Engineer"
	if d.page == "Mission" {
		id = "org-cto"
		title = "Virtual CTO"
	}
	ui.Column(c).FillHeight().Width(width).Shrink(0).Border(1, plLine).BorderWidth(0, 0, 0, 1).Background(plWhite).Padding(18, 16).Gap(14).Children(func() {
		ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(9).Children(func() {
			plBadge(c, id)
			plInfo(c, title, "Local briefing  /  "+d.ticket())
		})
		ui.Row(c).Gap(7).Children(func() {
			if plButton(c, "Voice", plPhone, plMint, false) {
				d.modal = "voice"
			}
			if plButton(c, "Video", plVideo, plPurple, false) {
				d.modal = "video"
			}
			if plButton(c, "Focus", plShell, plBlue, false) {
				d.focus(id)
			}
		})
		if d.modal == "voice" || d.modal == "video" {
			ui.Column(c).FillWidth().Padding(12).Gap(9).Background(plWash).Radius(10).Children(func() {
				if d.modal == "voice" {
					plInfo(c, "Sheepdog · local handoff", "Start the loopback listener first. Voice needs a provider account. This page can see all agents on this pilot Core.")
					if plButton(c, "Open Sheepdog", lgIOpen, plMint, false) {
						c.OpenURL("http://127.0.0.1:7777/voice")
					}
					if plButton(c, "Scripted demo", nil, plBlue, false) {
						c.OpenURL("http://127.0.0.1:7778/voice")
					}
				} else {
					meeting := plMeeting(os.Getenv("PLANEO_TAVUS_" + strings.ToUpper(id[:strings.IndexByte(id, '-')]) + "_URL"))
					if meeting == "" {
						plInfo(c, "Tavus · offline", "No approved room for this role. Draft an agenda here. Nothing is sent.")
					} else {
						plInfo(c, "Tavus · external meeting", "Join only with consent. Your browser handles the microphone and camera. No briefing will be sent.")
						if plButton(c, "Join room", lgIOpen, plPurple, false) {
							c.OpenURL(meeting)
						}
					}
					if plButton(c, "Draft agenda", nil, plBlue, false) {
						d.modal = "agenda"
					}
				}
				if plButton(c, "Dismiss", nil, plMuted, false) {
					d.modal = ""
				}
			})
		}
		plHR(c)
		ui.Scroll(c.Key("talk" + id)).Grow(1).MinHeight(0).FillWidth().Children(func() {
			ui.Column(c).FillWidth().Gap(13).Children(func() {
				plLabel(c, "Crew briefing")
				if d.page == "Mission" {
					plText(c, "Both crews have active work. Open the owning crew to see its evidence and decide what to share.", 14, 500, plInk)
					return
				}
				question := "Can we ship the voting app?"
				if d.crew == 1 {
					question = "Is checkout ready for release?"
				}
				bubble := func(q, a string) {
					ui.Column(c).FillWidth().Padding(12).Radius(10).Background(ui.Hex("#EEF2FF")).Children(func() { plText(c, q, 13, 550, plBlue) })
					plText(c, a, 13.5, 450, plInk).Selectable()
				}
				bubble(question, d.summary())
				ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() { plTag(c, "Human review", plGold); plSingle(c, "2 source references", 11, 500, plMuted) })
				plHR(c)
				plLabel(c, "Delegation")
				for _, slot := range team.Squad.Slots {
					if slot.Area == "de" {
						continue
					}
					key := slot.UnitID
					b := ui.ButtonBase(c.Key("delegate" + key)).Height(34).AlignItems(ui.Center).FillWidth().PaddingX(5).Gap(9).Radius(7).Label(slot.Unit.Callsign)
					if d.seat == key || b.Hovered() {
						b.Background(plWash)
					}
					b.Children(func() {
						if slot.Area != "principal" {
							ui.Box(c).Width(8)
							plIcon(c, icChevR, plSoft, 11)
						}
						plBadge(c, key)
						plSingle(c, strings.TrimSuffix(slot.Unit.Callsign, " Engineer"), 12.5, 550, plInk).Grow(1)
						plSingle(c, slot.Unit.Agent, 11, 500, plMuted)
					})
					if b.Clicked() {
						d.focus(key)
					}
				}
				if d.modal == "agenda" {
					plSection(c, "Meeting draft · "+d.ticket(), "Review the release evidence, assign missing checks and agree the next human decision. Nothing sent.")
				}
				for _, turn := range d.Turns[d.ticket()] {
					bubble(turn.Question, turn.Answer)
				}
			})
		})
		if d.page != "Mission" {
			plText(c, "Local answers from the demo record", 11, 450, plMuted)
			ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(6).Children(func() {
				input := ui.TextInput(c.Key("ask"+d.ticket()), &d.ask).Height(35).Background(plWash).Radius(7).TextColor(plInk).FontSize(12).Placeholder("Ask who needs review…").PaddingX(9).Grow(1).MinWidth(0)
				clicked := plButton(c, "Ask", nil, plBlue, true)
				if input.Submitted() || clicked {
					d.answer()
				}
			})
		}
	})
}
