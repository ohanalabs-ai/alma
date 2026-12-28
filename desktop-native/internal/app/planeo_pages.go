//go:build !js

package app

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/yetone/alma/desktop-native/internal/theme"
)

func plInfo(c *ui.Context, title, desc string) {
	ui.Column(c).Grow(1).MinWidth(0).Gap(3).Children(func() {
		plSingle(c, title, 14, 610, plInk)
		if desc != "" {
			plText(c, desc, 12.5, 450, plMuted)
		}
	})
}
func plSection(c *ui.Context, title, desc string) {
	plPanel(c).Children(func() { plInfo(c, title, desc) })
}
func plPair(c *ui.Context, left, right string, col ui.Color) {
	ui.Row(c).FillWidth().Gap(9).AlignItems(ui.Center).Children(func() {
		plSingle(c, left, 13, 520, plInk).Grow(1)
		plTag(c, right, col)
	})
}
func (d *plDesk) tabs(c *ui.Context, names ...string) string {
	if d.tab == "" {
		d.tab = names[0]
	}
	ui.Row(c).Gap(5).Children(func() {
		for _, s := range names {
			if plButton(c, s, nil, plBlue, s == d.tab) {
				d.tab = s
			}
		}
	})
	return d.tab
}
func (d *plDesk) body(c *ui.Context) {
	team := d.team()
	ticket := d.ticket()
	switch d.page {
	case "Board":
		d.board(c)
	case "Work plan":
		if d.modal == "run" {
			plPanel(c).Children(func() {
				plInfo(c, "Review "+ticket+" with "+d.method(), "Launch the local MCP to A2A rehearsal with synthetic evidence. No merge or external write.")
				ui.Row(c).Gap(8).Children(func() {
					if plButton(c, "Run fixture", lgIPlay, plMint, true) {
						d.run()
						d.modal = ""
					}
					if plButton(c, "Cancel", nil, plMuted, false) {
						d.modal = ""
					}
				})
			})
		}
		if d.busy {
			plTag(c, "Running local handoff…", plBlue)
		}
		if r, ok := d.Runs[ticket]; ok {
			plSection(c, r.Status, fmt.Sprintf("%s  /  %d events  /  %s", r.Mode, r.Count, r.Path))
		}
		plPanel(c).Children(func() {
			plPair(c, "Coordination method", d.method(), plPurple)
			for n := 0; n < 12; n += 4 {
				ui.Row(c).Gap(7).Children(func() {
					for _, m := range plMethods[n : n+4] {
						if plButton(c, m, nil, plBlue, m == d.method()) {
							d.Methods[ticket] = m
							d.modal = ""
							d.save()
						}
					}
				})
			}
			if plButton(c, "Prepare review", lgIPlay, plBlue, true) {
				d.modal = "run"
			}
		})
		d.planGraph(c)
	case "Pull requests":
		plPanel(c).Children(func() {
			plPair(c, "Proposed change · "+ticket, "Local draft", plGold)
			for _, repo := range team.Repos {
				plSingle(c, repo+"    /    "+team.Prefix+"-github   →   main", 13, 500, plInk).Font(theme.FontMono)
			}
			plHR(c)
			plInfo(c, "Human review required", d.summary())
			decision := d.Decisions[ticket]
			if decision == "" {
				decision = "Waiting for reviewer"
			}
			plTag(c, decision, plPurple)
			ui.Row(c).Gap(7).Children(func() {
				for _, s := range []string{"Request evidence", "Accept briefing", "Reset"} {
					if plButton(c, s, nil, plBlue, false) {
						d.Decisions[ticket] = map[string]string{"Request evidence": "Changes requested", "Accept briefing": "Brief accepted locally"}[s]
						d.save()
					}
				}
			})
		})
		plSection(c, "Approval boundary", "This decision applies to the briefing only. No remote PR, branch protection check or GitHub approval was created.")
		if plButton(c, "Inspect GitHub worktree", plPr, plBlue, true) {
			d.focus(team.Prefix + "-github")
			d.cmd = "git status -sb"
		}
	case "Legion":
		plPanel(c).Children(func() {
			plPair(c, "Standing squad", team.Squad.Formation+" formation", plBlue)
			for _, slot := range team.Squad.Slots {
				b := ui.ButtonBase(c.Key(slot.UnitID)).FillWidth().Height(61).Gap(11).PaddingX(10).AlignItems(ui.Center).Radius(7).Label(slot.Unit.Callsign)
				if d.seat == slot.UnitID || b.Hovered() {
					b.Background(plWash)
				}
				b.Children(func() {
					plBadge(c, slot.UnitID)
					plInfo(c, slot.Unit.Callsign, slot.Why)
					plTag(c, slot.Unit.Agent, plColor(slot.Area))
					plIcon(c, plShell, plMuted, 16)
				})
				if b.Clicked() {
					d.focus(slot.UnitID)
				}
			}
		})
		plSection(c, "Standing orders", "Independent worktrees  /  human sign-off  /  no direct push to main. Select a member to inspect their terminal. Model names describe intended assignments.")
	case "Workspaces":
		plPanel(c).Children(func() {
			plPair(c, "Local workstation", "Herdr Core", plMint)
			for i, repo := range team.Repos {
				plHR(c)
				plInfo(c, repo, filepath.Join("trees", d.seat, repo))
				if plButton(c, "Inspect repository "+fmt.Sprint(i+1), plShell, plBlue, false) {
					d.agent = false
					d.pending = ""
					d.cmd = "git -C ../" + repo + " status -sb"
				}
			}
		})
		plPanel(c).Children(func() {
			plPair(c, "Kubernetes sandbox", "Not connected", plGold)
			plInfo(c, "kind  /  kagent  /  Substrate", "105 rendered objects and 30 validated agent resources. gVisor execution needs a live workstation check.")
			plPair(c, "Remote transport", "A2A fixture", plBlue)
			plPair(c, "Node connection", "SSH / Tailscale planned", plMuted)
		})
		plSection(c, "Isolated browser", "Use a dedicated profile per worktree when validating a preview. No personal browser or session cookie is imported.")
	case "Rekorda":
		d.memory(c)
	case "Security":
		d.security(c)
	case "Receipts":
		rows, sum := d.evidence()
		plPanel(c).Children(func() {
			plPair(c, "Signed example · "+ticket, fmt.Sprintf("%d events", len(rows)), plMint)
			plInfo(c, "Agent Custody  +  OpenExecution", "Source SHA-256 prefix  "+sum+"   /   archived fixture")
			for i, r := range rows {
				actor := strings.TrimPrefix(fmt.Sprint(r["actor"]), team.Squad.ID+"/")
				plPair(c, fmt.Sprintf("%02d    %s    /    %s", i+1, actor, r["tool"]), fmt.Sprint(r["status"]), plMint)
			}
		})
		if r, ok := d.Runs[ticket]; ok {
			plSection(c, "Latest local run · "+r.Mode, r.Status+"  /  "+r.Path)
		}
		plSection(c, "Verification scope", "The sample covers reported actions. Interactive terminal commands are outside the signed run. Verify with independently retained anchors.")
	case "Skills & MCP":
		plPanel(c).Children(func() {
			plPair(c, "Shared tool catalog", "Local fixtures", plMint)
			for _, row := range [][2]string{{"Search", "search_evidence"}, {"GitHub", "github_evidence"}, {"Kubernetes", "kubernetes_evidence"}, {"Principal", "review_ticket"}} {
				plPair(c, row[0], row[1], plBlue)
			}
			plText(c, "The Compozy fixture bindings are available in the kit. Alma uses the local review adapter. No blanket OAuth grant.", 12, 400, plMuted)
		})
		plPanel(c).Children(func() {
			plLabel(c, "Skills in the reviewed kit")
			for _, s := range []string{"planeo-staff", "planeo-request", "planeo-pq-review"} {
				plPair(c, s, "Opt-in", plPurple)
			}
		})
		plSection(c, "Review gate", "Require an approved version, source, tools, namespace and reviewer before enabling a new skill or promoting a role.")
	case "Routes":
		plPanel(c).Children(func() {
			plPair(c, "Harness profiles", "Configuration guide", plBlue)
			for _, pair := range [][2]string{{"Claude Code", "Anthropic · AWS Bedrock · Vertex AI"}, {"Codex", "ChatGPT · Azure OpenAI · Bedrock"}, {"Gemini / Antigravity", "Google Cloud"}, {"Local inference", "Ollama · llama.cpp"}} {
				plPair(c, pair[0], pair[1], plPurple)
			}
			plText(c, "Login stays with the harness. Route labels record declared settings. Billing and deployment identity require independent checks.", 12, 450, plMuted)
		})
		plSection(c, "Voice · Sheepdog", "The phone opens Sheepdog on loopback. Start in text-only mode, then enable an approved voice provider. Live model entitlement and WebRTC remain separate checks.")
		plSection(c, "Video · Tavus", "Proposed meeting flow with consent, short-lived room links and scoped Rekorda access. No meeting invitation is sent.")
	case "Mission":
		for i, crew := range d.Crews {
			plPanel(c).Children(func() {
				n := map[string]int{}
				for _, card := range crew.Cards {
					n[d.column(card)]++
				}
				plPair(c, crew.Squad.Name, crew.Board.ID, plBlue)
				plInfo(c, fmt.Sprintf("%d in progress      %d in review      %d done", n["doing"], n["review"], n["done"]), strings.Join(crew.Repos, "  +  "))
				if plButton(c.Key(crew.Prefix), "Open crew", icChevR, plBlue, false) {
					d.selectCrew(i)
				}
			})
		}
		plSection(c, "Organization scope", "Only ticket counts and approved summaries belong here. The pilot has no organization-wide retrieval authority.")
	}
}
func (d *plDesk) planGraph(c *ui.Context) {
	team := d.team()
	paths := []string{"Kubernetes + Docker", "GitHub traces both results", "Principal reconciles evidence"}
	if d.crew == 1 {
		paths = []string{"Checkout API  +  Payment image", "Principal compares both reports"}
	}
	plPanel(c).Children(func() {
		plPair(c, "Dependencies · "+d.ticket(), "Default plan", plMint)
		for i, s := range paths {
			ui.Row(c).Gap(10).AlignItems(ui.Center).Children(func() {
				plTag(c, fmt.Sprintf("0%d", i+1), plBlue)
				plIcon(c, plLink, plMuted, 16)
				plText(c, s, 13, 550, plInk)
			})
		}
		plHR(c)
		plInfo(c, "Human decision", team.Cards[5].Body)
	})
}
func (d *plDesk) board(c *ui.Context) {
	team := d.team()
	if d.card >= 0 {
		card := team.Cards[d.card]
		plPanel(c).Children(func() {
			plPair(c, card.ID+"    /    "+card.Title, d.column(card), plPurple)
			plInfo(c, d.Seats[card.Chat.PaneID].Title, card.Body)
			ui.Row(c).Gap(5).Children(func() {
				for i, col := range bdColumns {
					if plButton(c, plLabels[i], nil, plBlue, d.column(card) == col) {
						d.Columns[card.ID] = col
						d.save()
					}
				}
				if plButton(c, "Close", lgIX, plMuted, false) {
					d.card = -1
				}
			})
		})
	}
	w, _ := c.Size()
	if w < 1300 && d.chat {
		for i, col := range bdColumns {
			d.lane(c, col, i, true)
		}
		return
	}
	ui.Row(c).FillWidth().Gap(11).AlignItems(ui.Start).Children(func() {
		for i, col := range bdColumns {
			d.lane(c, col, i, false)
		}
	})
}
func (d *plDesk) lane(c *ui.Context, col string, n int, stack bool) {
	tone := []ui.Color{plMuted, plBlue, plGold, plMint}[n]
	count := 0
	for _, t := range d.team().Cards {
		if d.column(t) == col {
			count++
		}
	}
	wrap := ui.Column(c.Key(col)).Gap(10).MinWidth(0)
	if !stack {
		wrap.Grow(1).Basis(0)
	} else {
		wrap.FillWidth()
	}
	wrap.Children(func() {
		ui.Row(c).FillWidth().Height(31).Gap(7).AlignItems(ui.Center).Children(func() {
			plDot(c, tone)
			plSingle(c, plLabels[n], 13, 600, plInk)
			ui.Spacer(c)
			plTag(c, fmt.Sprint(count), tone)
		})
		for i, t := range d.team().Cards {
			if d.column(t) != col {
				continue
			}
			owner := t.Chat.PaneID
			b := ui.ButtonBase(c.Key(t.ID)).Label(t.Title).FillWidth().Column().AlignItems(ui.Start).Radius(11).Border(1, plLine).Padding(13).Gap(10).Background(plWhite)
			if d.card == i || b.Hovered() {
				b.Border(1.5, plBlue)
			}
			b.Children(func() {
				plSingle(c, t.ID, 11, 500, plMuted).Font(theme.FontMono)
				plText(c, t.Title, 14, 620, plInk).MaxLines(3).TextAlign(ui.Start)
				plText(c, t.Body, 12, 420, plMuted).TextAlign(ui.Start).MaxLines(3)
				ui.Row(c).Gap(7).FillWidth().AlignItems(ui.Center).Children(func() {
					plBadge(c, owner)
					plSingle(c, d.Seats[owner].Harness, 12, 500, plMuted)
					ui.Spacer(c)
					plIcon(c, plShell, plMuted, 14)
				})
			})
			if b.Clicked() {
				d.card = i
				d.focus(owner)
			}
		}
	})
}
func (d *plDesk) memory(c *ui.Context) {
	t := d.ticket()
	switch d.tabs(c, "Observations", "OKF", "Graph", "Evidence") {
	case "Observations":
		plPanel(c).Children(func() {
			plPair(c, "Working memory", "Local • "+d.seat, plPurple)
			plText(c, "Capture a private observation in the selected seat. A human can promote it to crew evidence.", 12.5, 430, plMuted)
			ui.Row(c).Gap(8).FillWidth().Children(func() {
				e := ui.TextInput(c.Key("new"+d.seat), &d.note).Height(34).MinWidth(0).Grow(1).Background(plWash).Radius(7).FontSize(13).PaddingX(8).TextColor(plInk).Placeholder("Observation and source reference")
				add := plButton(c, "Retain", nil, plBlue, true)
				if e.Submitted() || add {
					d.addNote()
				}
			})
		})
		for i, n := range d.Notes[t] {
			if n.Owner != d.seat && !n.Reviewed {
				continue
			}
			plPanel(c.Key(i)).Children(func() {
				plInfo(c, n.Owner, n.Text)
				if n.Reviewed {
					plTag(c, "Reviewed • crew", plMint)
				} else if plButton(c, "Promote to crew", nil, plMint, false) {
					d.Notes[t][i].Reviewed = true
					d.save()
				}
			})
		}
		plSection(c, "Seed evidence · "+t, d.summary())
	case "OKF":
		plPanel(c).Children(func() {
			plLabel(c, "Open Knowledge Format  /  preview")
			for _, s := range []string{"---", "type: release_review", "crew: " + d.team().Squad.ID, "ticket: " + t, "---", "# " + d.team().Cards[0].Title, d.summary()} {
				plText(c, s, 13, 460, plInk).Font(theme.FontMono)
			}
			for _, n := range d.Notes[t] {
				if n.Reviewed {
					plText(c, n.Text, 13, 500, plMint)
				}
			}
		})
	case "Graph":
		plPanel(c).Children(func() {
			plPair(c, "Rekorda relationships", "Local projection", plPurple)
			chain := []string{"vote", "Redis", "worker", "PostgreSQL", "result"}
			if d.crew == 1 {
				chain = []string{"GitOps", "checkout", "payment", "image digest", "build evidence"}
			}
			for i, node := range chain {
				ui.Row(c).Gap(10).AlignItems(ui.Center).Children(func() {
					plIcon(c, plLink, plBlue, 17)
					if i > 0 {
						plSingle(c, chain[i-1], 13, 530, plMuted)
						plIcon(c, icChevR, plMuted, 16)
					}
					plTag(c, node, plBlue)
				})
			}
			plText(c, "Illustrative service path. Export reviewed observations for Neo4j separately.", 12, 460, plMuted)
		})
	case "Evidence":
		plSection(c, "Why is the release on hold?", d.summary())
		for _, n := range d.Notes[t] {
			if n.Reviewed {
				plSection(c, n.Source, n.Text)
			}
		}
		plSection(c, "Memory boundaries", "Local working notes stand in for Hindsight banks. Preserve evidence independently and verify before importing into a shared graph.")
	}
}
func (d *plDesk) security(c *ui.Context) {
	switch d.tabs(c, "Findings", "Post-quantum", "Blast radius") {
	case "Findings":
		plPanel(c).Children(func() {
			plPair(c, "Evidence coverage · sample", d.ticket(), plGold)
			rows := []string{"Image digest", "Build provenance", "Current SBOM", "Vulnerability scan", "Release approval"}
			for _, s := range rows {
				plPair(c, s, "Missing", plGold)
			}
			plText(c, "No CVE count is asserted without a current, scoped scanner report.", 12, 460, plMuted)
		})
		plSection(c, "Control evidence", "CMMC and FIPS require independent evidence and owner review. The 52-item evaluation backlog is bundled with the pilot.")
	case "Post-quantum":
		plPanel(c).Children(func() {
			plPair(c, "Signed inventory", "Separate fixture", plPurple)
			plInfo(c, "Invoice signer · RS256", "Owner review required. Confirm active use and data lifetime, pilot a compatible migration, retest consumers and retain rollback evidence.")
			plPair(c, "Report signature", "ML-DSA-65", plMint)
			plPair(c, "Scope", "Artifact integrity", plBlue)
			plPair(c, "Certification", "Not assessed", plGold)
		})
	case "Blast radius":
		raw, err := os.ReadFile(filepath.Join(d.kit, "evidence/migration/impact.json"))
		var v struct {
			Affected []struct {
				Path string
				Hops int
			}
		}
		if err != nil || json.Unmarshal(raw, &v) != nil {
			plSection(c, "Missing fixture", "Check PLANEO_KIT.")
			return
		}
		plPanel(c).Children(func() {
			plPair(c, "Graphify + Ripwire", "Separate fixture", plMint)
			plInfo(c, "signer.py", "Recorded reverse callers in the pinned Python fixture.")
			for _, a := range v.Affected {
				plPair(c, a.Path, fmt.Sprintf("Distance %d", a.Hops), plBlue)
			}
			plHR(c)
			plText(c, "Validate checkout, submission and the integration test before changing the signer.", 13, 500, plInk)
		})
	}
}
