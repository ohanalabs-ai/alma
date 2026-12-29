//go:build !js

package app

import (
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

func TestPlaneoDesk(t *testing.T) {
	dir := os.Getenv("PLANEO_CAPTURE")
	root := os.Getenv("PLANEO_TEST_HOME")
	if root == "" || dir == "" {
		t.Skip("set PLANEO_TEST_HOME to a disposable lab and PLANEO_CAPTURE to an output directory")
	}
	d, e := plOpen(root)
	if e != nil {
		t.Fatal(e)
	}
	if len(d.Turns)+len(d.Notes)+len(d.Runs)+len(d.Columns) > 0 {
		t.Fatal("capture only disposable pilot state")
	}
	if e = os.MkdirAll(dir, 0700); e != nil {
		t.Fatal(e)
	}
	tt := ui.NewTester(d.view, 1540, 960)
	shot := func(name string) {
		t.Helper()
		for i := 0; i < 50; i++ {
			tt.Frame()
			if d.screen != "" && !d.reading && !d.busy {
				break
			}
			time.Sleep(60 * time.Millisecond)
		}
		f, err := os.Create(filepath.Join(dir, name+".png"))
		if err != nil {
			t.Fatal(err)
		}
		defer f.Close()
		if err = png.Encode(f, tt.Image()); err != nil {
			t.Fatal(err)
		}
		t.Log("rendered", name, d.target())
	}
	click := func(s string) {
		t.Helper()
		if err := tt.Click(s); err != nil {
			t.Fatalf("click %q: %v, %v", s, err, tt.Texts())
		}
		tt.Frame()
	}
	shot("01-board")
	if !strings.Contains(d.screen, "vote-principal") {
		t.Fatal(d.screen)
	}
	click("Check workload readiness")
	if d.seat != "vote-k8s" {
		t.Fatal("card owner mismatch")
	}
	shot("02-owner")
	click("git status")
	click("Send")
	shot("03-confirm")
	click("Confirm")
	time.Sleep(350 * time.Millisecond)
	d.last = time.Time{}
	tt.Frame()
	shot("04-shell")
	if !strings.Contains(d.screen, "git status -sb") {
		t.Fatal(d.screen)
	}
	click("Legion")
	shot("05-legion")
	click("Work plan")
	click("Prepare review")
	click("Run fixture")
	deadline := time.Now().Add(30 * time.Second)
	for d.busy && time.Now().Before(deadline) {
		time.Sleep(100 * time.Millisecond)
		tt.Frame()
	}
	if d.Runs["VOTE-18"].Count != 8 {
		t.Fatal(d.Runs)
	}
	shot("06-plan")
	click("Pull requests")
	click("Request evidence")
	shot("07-human")
	click("Workspaces")
	shot("08-workspaces")
	click("Rekorda")
	d.note = "V2 has no digest. Ask the build owner for provenance."
	tt.Frame()
	click("Retain")
	click("Promote to crew")
	shot("09-memory")
	click("OKF")
	shot("10-okf")
	click("Graph")
	shot("11-graph")
	click("Security")
	shot("12-security")
	click("Post-quantum")
	shot("13-migration")
	click("Blast radius")
	shot("14-impact")
	click("Receipts")
	shot("15-receipts")
	click("Skills & MCP")
	shot("16-tools")
	click("Routes")
	shot("17-routes")
	click("Voice")
	shot("18-voice")
	click("Dismiss")
	click("Video")
	shot("19-video")
	click("Mission")
	shot("20-cto")
	d.selectCrew(1)
	tt.Frame()
	shot("21-boutique")
	if strings.Contains(d.screen, "vote-") || len(d.Notes[d.ticket()]) != 0 {
		t.Fatal("leaked crew state")
	}
	click("Work plan")
	click("Prepare review")
	click("Run fixture")
	deadline = time.Now().Add(30 * time.Second)
	for d.busy && time.Now().Before(deadline) {
		time.Sleep(100 * time.Millisecond)
		tt.Frame()
	}
	if d.Runs["SHOP-42"].Count != 5 {
		t.Fatal(d.Runs)
	}
	shot("22-boutique-plan")
	d.cmd = "wrong seat"
	d.pending = d.cmd
	d.selectCrew(0)
	if d.pending != "" || d.cmd != "" {
		t.Fatal("stale command")
	}
	again, err := plOpen(root)
	if err != nil || len(again.Notes["VOTE-18"]) != 1 || again.Decisions["VOTE-18"] != "Changes requested" {
		t.Fatal("state did not reopen", err)
	}
}
func TestPlaneoScope(t *testing.T) {
	d := plDesk{plPilot: plPilot{Crews: []plCrew{{}, {}}}}
	d.Crews[0].Squad.ID = "crew-a"
	d.Seats = map[string]plSeat{"b": {Crew: "crew-b"}}
	d.focus("b")
	if d.seat != "" {
		t.Fatal("cross-crew focus")
	}
	d.pending = "pwd"
	d.cmd = "pwd"
	d.resetShell()
	if d.pending != "" || d.cmd != "" {
		t.Fatal("pending operation retained")
	}
}

func TestPlaneoMeeting(t *testing.T) {
	ok := "https://tavus.daily.co/room"
	if plMeeting(ok) != ok {
		t.Fatal("valid meeting rejected")
	}
	for _, s := range []string{"http://tavus.daily.co/test", "https://tavus.daily.co.example.org/test", "https://user@tavus.daily.co/room", ok + "/nested", ok + "%2Fmore", ok + "#frag", "javascript:foo"} {
		if plMeeting(s) != "" {
			t.Fatal("unexpected meeting accepted")
		}
	}
}

// Separate opt-in. Only capture the onboarding prompts of disposable CLI installations.
func TestPlaneoOnboarding(t *testing.T) {
	if os.Getenv("PLANEO_TEST_ONBOARDING") != "fresh" {
		t.Skip("requires two unauthenticated disposable agent sessions")
	}
	d, err := plOpen(os.Getenv("PLANEO_TEST_HOME"))
	if err != nil {
		t.Fatal(err)
	}
	d.selectCrew(1)
	for _, tc := range []struct{ seat, text, name string }{{"shop-de", "Sign in with ChatGPT", "25-codex"}, {"shop-principal", "Welcome to Claude Code", "26-claude"}} {
		d.focus(tc.seat)
		d.agent = true
		d.expand = true
		d.resetShell()
		tt := ui.NewTester(d.view, 1540, 960)
		for i := 0; i < 40; i++ {
			tt.Frame()
			if strings.Contains(d.screen, tc.text) {
				break
			}
			time.Sleep(100 * time.Millisecond)
		}
		if !strings.Contains(d.screen, tc.text) {
			t.Fatalf("expected initial prompt at %s", tc.seat)
		}
		f, err := os.Create(filepath.Join(os.Getenv("PLANEO_CAPTURE"), tc.name+".png"))
		if err != nil {
			t.Fatal(err)
		}
		if err = png.Encode(f, tt.Image()); err != nil {
			t.Fatal(err)
		}
		f.Close()
	}
}
