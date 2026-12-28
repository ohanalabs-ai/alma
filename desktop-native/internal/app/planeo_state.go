//go:build !js

package app

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"github.com/yetone/alma/desktop-native/internal/api"
	"github.com/yetone/alma/desktop-native/internal/herdr"
)

// The pilot uses Alma's Legion and Boards wire types without writing the operator's real boards.
type plCrew struct {
	Squad  api.LegionSquad
	Board  bdBoard
	Cards  []bdCard
	Repos  []string
	Prefix string
}
type plSeat struct {
	Name, Crew, Title, Harness, Address, Route string
	Trees                                      []string
}
type plPilot struct {
	Tag   string
	Crews []plCrew
	Seats map[string]plSeat
}
type plPost struct {
	Owner, Text, Source string
	Reviewed            bool
}
type plTurn struct{ Question, Answer string }
type plRun struct {
	Mode, Status, Path string
	Count              int
}
type plSaved struct {
	Columns   map[string]string
	Methods   map[string]string
	Notes     map[string][]plPost
	Turns     map[string][]plTurn
	Decisions map[string]string
	Runs      map[string]plRun
}
type plResult struct {
	Key, Text, Err string
	Run            *plRun
}
type plDesk struct {
	plPilot
	plSaved
	root, hc, kit, seat, page, tab, cmd, ask, note, screen, msg, modal, filter string
	crew, card                                                                 int
	chat, expand, busy, reading, agent                                         bool
	pending                                                                    string
	last                                                                       time.Time
	updates                                                                    chan plResult
}

var plMethods = []string{"auto", "single", "fixed", "parallel", "sequence", "handoff", "supervisor", "network", "debate", "critique", "approval", "router"}
var plRoles = []string{"de", "principal", "k8s", "docker", "github"}
var plLabels = []string{"Backlog", "In progress", "Review", "Done"}

func plOpen(root string) (*plDesk, error) {
	path, e := filepath.Abs(root)
	if e != nil {
		return nil, e
	}
	fi, e := os.Lstat(path)
	if e != nil || !fi.IsDir() || fi.Mode().Perm()&0077 != 0 {
		return nil, errors.New("expected a private Planeo pilot directory")
	}
	hc, e := exec.LookPath("hc")
	if e != nil {
		return nil, e
	}
	raw, e := os.ReadFile(filepath.Join(path, "pilot.json"))
	if e != nil {
		return nil, e
	}
	d := &plDesk{root: path, hc: hc, kit: os.Getenv("PLANEO_KIT"), page: "Board", chat: true, seat: "vote-principal", card: -1, updates: make(chan plResult, 8)}
	if e = json.Unmarshal(raw, &d.plPilot); e != nil {
		return nil, e
	}
	if len(d.Crews) != 2 || len(d.Seats) != 11 || len(d.Tag) != 24 {
		return nil, errors.New("invalid pilot")
	}
	for i, c := range d.Crews {
		if c.Prefix != []string{"vote", "shop"}[i] || c.Squad.ID != []string{"demo-website", "demo-presentation"}[i] || c.Board.ID != []string{"VOTE-18", "SHOP-42"}[i] || c.Board.Workspace != c.Squad.ID || c.Squad.Cwd != c.Board.SpaceDir || len(c.Squad.Slots) != 5 || len(c.Cards) != 6 || len(c.Repos) != i+1 {
			return nil, errors.New("workspace mismatch")
		}
		for k, s := range c.Squad.Slots {
			seat := d.Seats[s.UnitID]
			if s.Unit == nil || s.UnitID != c.Prefix+"-"+plRoles[k] || seat.Name != s.UnitID || seat.Crew != c.Squad.ID || len(seat.Trees) != len(c.Repos) {
				return nil, errors.New("invalid seat")
			}
		}
		for _, card := range c.Cards {
			if card.Chat == nil || len(d.Seats[card.Chat.PaneID].Trees) == 0 || card.BoardID != c.Board.ID || d.Seats[card.Chat.PaneID].Crew != c.Squad.ID || card.Cwd != d.Seats[card.Chat.PaneID].Trees[0] {
				return nil, errors.New("cross-crew assignment")
			}
		}
	}
	if cto := d.Seats["org-cto"]; cto.Name != "org-cto" || cto.Crew != "planeo.dev" {
		return nil, errors.New("invalid organization seat")
	}
	for k, s := range d.Seats {
		if s.Name != k || len(s.Trees) == 0 || filepath.Dir(s.Trees[0]) != filepath.Join(path, "trees", k) || s.Address == "" {
			return nil, errors.New("unknown target")
		}
	}
	d.plSaved = plSaved{Columns: map[string]string{}, Methods: map[string]string{}, Notes: map[string][]plPost{}, Turns: map[string][]plTurn{}, Decisions: map[string]string{}, Runs: map[string]plRun{}}
	if buf, err := os.ReadFile(filepath.Join(path, "review.json")); err == nil {
		if err = json.Unmarshal(buf, &d.plSaved); err != nil {
			return nil, err
		}
	} else if !os.IsNotExist(err) {
		return nil, err
	}
	if d.Columns == nil || d.Methods == nil || d.Notes == nil || d.Turns == nil || d.Decisions == nil || d.Runs == nil {
		return nil, errors.New("incomplete pilot state")
	}
	for ticket, notes := range d.Notes {
		var scope string
		for _, team := range d.Crews {
			if ticket == team.Board.ID {
				scope = team.Squad.ID
			}
		}
		for _, n := range notes {
			if scope == "" || d.Seats[n.Owner].Crew != scope {
				return nil, errors.New("invalid observation scope")
			}
		}
	}
	return d, nil
}
func (d *plDesk) save() {
	b, e := json.MarshalIndent(d.plSaved, "", "  ")
	if e == nil {
		var f *os.File
		f, e = os.CreateTemp(d.root, ".review-*")
		if e == nil {
			_, e = f.Write(b)
			if err := f.Close(); e == nil {
				e = err
			}
			if e == nil {
				e = os.Rename(f.Name(), filepath.Join(d.root, "review.json"))
			}
		}
	}
	if e != nil {
		d.msg = "Cannot save this review. Check the pilot directory."
	}
}
func (d *plDesk) team() *plCrew  { return &d.Crews[d.crew] }
func (d *plDesk) ticket() string { return d.team().Board.ID }
func (d *plDesk) method() string {
	if m := d.Methods[d.ticket()]; m != "" {
		return m
	}
	return "auto"
}
func (d *plDesk) column(card bdCard) string {
	if s := d.Columns[card.ID]; s != "" {
		return s
	}
	return card.Column
}
func (d *plDesk) focus(key string) {
	if key != "org-cto" && d.Seats[key].Crew != d.team().Squad.ID {
		return
	}
	d.seat = key
	d.agent = false
	d.resetShell()
}
func (d *plDesk) resetShell() {
	d.cmd = ""
	d.screen = ""
	d.pending = ""
	d.note = ""
	d.last = time.Time{}
	d.msg = ""
}
func (d *plDesk) selectCrew(idx int) {
	d.crew = idx
	d.card = -1
	d.ask = ""
	d.tab = ""
	d.modal = ""
	d.page = "Board"
	d.focus(d.team().Prefix + "-principal")
}
func (d *plDesk) openPage(page string) {
	d.page = page
	d.modal = ""
	d.card = -1
	d.tab = ""
	d.msg = ""
	d.expand = false
	if page == "Mission" {
		d.focus("org-cto")
	} else if d.seat == "org-cto" {
		d.focus(d.team().Prefix + "-principal")
	}
}
func (d *plDesk) target() string {
	if d.agent {
		return d.seat + "-agent"
	}
	return d.seat
}
func (d *plDesk) call(args ...string) ([]byte, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, d.hc, args...)
	cmd.Dir = d.root
	cmd.Env = []string{"HOME=" + filepath.Join(d.root, "home"), "SHELL=/bin/bash", "HC_SESSION=planeo", "PATH=" + os.Getenv("PATH")}
	return cmd.Output()
}
func (d *plDesk) terminal(seat plSeat, key, input string) plResult {
	r := plResult{Key: key}
	id := seat.Address
	if key == seat.Name+"-agent" {
		id = key
	}
	b, err := d.call("get", id, "--json")
	var item struct {
		Name, Cwd, Address, State string
		Labels                    map[string]string
	}
	if err != nil || json.Unmarshal(b, &item) != nil || item.Name != key || item.Cwd != seat.Trees[0] || item.Labels["planeo"] != d.Tag || item.Labels["crew"] != seat.Crew || (item.State != "live" && !(key == seat.Name+"-agent" && input == "" && item.State == "finished")) {
		r.Err = "Seat unavailable or changed. Check the pilot before sending."
		return r
	}
	if input != "" {
		if strings.ContainsAny(input, "\r\n\x00\x1b") || len(input) > 2000 {
			r.Err = "Enter one command or message."
			return r
		}
		if _, err = d.call("send", item.Address, "--", input); err != nil {
			r.Err = "Herdr refused this message."
			return r
		}
	}
	raw, err := d.call("read", item.Address, "--json", "--lines", "45")
	var screen struct{ Text string }
	if err != nil || json.Unmarshal(raw, &screen) != nil {
		r.Err = "Could not read this terminal."
		return r
	}
	r.Text = strings.TrimSpace(herdr.StripAnsi(screen.Text))
	if item.State == "finished" {
		r.Text += "\n[Agent ended • read only]"
	}
	return r
}
func (d *plDesk) poll(input string) {
	if d.reading && input == "" {
		return
	}
	if input == "" {
		d.reading = true
	}
	d.last = time.Now()
	seat, key := d.Seats[d.seat], d.target()
	go func() {
		res := d.terminal(seat, key, input)
		if input != "" {
			res.Key = "send/" + key
		}
		d.updates <- res
	}()
}
func (d *plDesk) drain() {
	for {
		select {
		case res := <-d.updates:
			if res.Run != nil {
				d.busy = false
				d.Runs[res.Key] = *res.Run
				d.save()
				continue
			}
			if strings.HasPrefix(res.Key, "send/") {
				if res.Key == "send/"+d.target() {
					d.msg = res.Err
					d.last = time.Time{}
				}
				continue
			}
			d.reading = false
			if res.Key == d.target() {
				d.screen = res.Text
				if res.Err != "" {
					d.screen = res.Err
				}
			}
		default:
			return
		}
	}
}
func (d *plDesk) run() {
	if d.busy {
		return
	}
	if !filepath.IsAbs(d.kit) {
		d.msg = "Launch through the pilot script to use the reviewed kit."
		return
	}
	t, m, prefix := d.ticket(), d.method(), d.team().Prefix
	d.busy = true
	go func() {
		run := plRun{Mode: m, Status: "Stopped • check local dependencies"}
		defer func() { d.updates <- plResult{Key: t, Run: &run} }()
		base := filepath.Join(d.kit, "planeo", "methods")
		work, err := os.MkdirTemp(d.root, "run-"+prefix+"-")
		if err != nil {
			return
		}
		out := filepath.Join(work, "result")
		ctx, cancel := context.WithTimeout(context.Background(), 120*time.Second)
		defer cancel()
		py := "python3"
		if path := os.Getenv("PLANEO_PY"); filepath.IsAbs(path) {
			py = path
		}
		args := []string{"-B", "-E", "-s", filepath.Join(base, "run.py"), "--job", filepath.Join(base, "cases", prefix+".json"), "--method", m, "--transport", "stub", "--friday", filepath.Join(d.kit, "friday-input"), "--out", out}
		if m == "approval" {
			args = append(args, "--confirm")
		}
		signed := filepath.IsAbs(os.Getenv("PLANEO_PY"))
		if signed {
			args = append(args, "--sign", "combined", "--trust", filepath.Join(work, "anchor.json"))
		}
		invoke := func(argv ...string) error {
			cmd := exec.CommandContext(ctx, py, argv...)
			cmd.Dir = work
			cmd.Env = []string{"PATH=" + os.Getenv("PATH"), "HOME=" + filepath.Join(d.root, "home")}
			return cmd.Run()
		}
		if err = invoke(args...); err != nil {
			return
		}
		raw, err := os.ReadFile(filepath.Join(out, "result.json"))
		var v struct {
			Status string
			Events int
		}
		if err != nil || json.Unmarshal(raw, &v) != nil || v.Status != "awaiting_human" {
			return
		}
		if signed {
			err = invoke("-I", filepath.Join(d.kit, "planeo", "receipts", "receipt.py"), "verify", "--bundle", filepath.Join(out, "receipts"), "--trust", filepath.Join(work, "anchor.json"), "--events", filepath.Join(out, "events.jsonl"))
			if err != nil {
				run.Status = "Verification failed"
				return
			}
			run.Status = "Verified • awaiting human"
		} else {
			run.Status = "Unsigned • awaiting human"
		}
		run.Count = v.Events
		run.Path = filepath.Base(work)
	}()
}
func (d *plDesk) evidence() ([]map[string]any, string) {
	prefix := d.team().Prefix
	path := filepath.Join(d.kit, "evidence", prefix, "events.jsonl")
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, "Launch with PLANEO_KIT set"
	}
	var rows []map[string]any
	for _, line := range strings.Split(strings.TrimSpace(string(data)), "\n") {
		var ev map[string]any
		if json.Unmarshal([]byte(line), &ev) != nil || ev["ticket"] != d.ticket() {
			return nil, "Scope mismatch"
		}
		rows = append(rows, ev)
	}
	return rows, fmt.Sprintf("%x", sha256.Sum256(data))[:16]
}
func (d *plDesk) addNote() {
	if strings.TrimSpace(d.note) == "" || d.seat == "org-cto" {
		return
	}
	t := d.ticket()
	d.Notes[t] = append(d.Notes[t], plPost{Owner: d.seat, Text: strings.TrimSpace(d.note), Source: t + " · operator"})
	d.note = ""
	d.save()
}
func (d *plDesk) answer() {
	q := strings.TrimSpace(d.ask)
	if q == "" {
		return
	}
	t := d.ticket()
	a := d.summary()
	if strings.Contains(strings.ToLower(q), "who") || strings.Contains(strings.ToLower(q), "owner") {
		a = ""
		for _, card := range d.team().Cards {
			if d.column(card) == "review" {
				a += card.ID + " · " + d.Seats[card.Chat.PaneID].Title + " needs review. "
			}
		}
		if a == "" {
			a = "No card currently awaits review."
		}
	} else if strings.Contains(strings.ToLower(q), "memory") {
		a = "No reviewed observations yet."
		for _, n := range d.Notes[t] {
			if n.Reviewed {
				a = n.Source + " · " + n.Text
			}
		}
	}
	d.Turns[t] = append(d.Turns[t], plTurn{Question: q, Answer: a})
	d.ask = ""
	d.save()
}
func (d *plDesk) summary() string {
	if d.crew == 0 {
		return "V1 shows the deployment is ready. V2 is missing the image digest. I would hold the release until GitHub can link the build to a commit."
	}
	return "Checkout depends on payment. The candidate image lacks build provenance and checkout test results. Review both repositories together."
}

// The opt-in native perspective uses the same MyGo surface as the rest of Alma.
func PlaneoLaunch(root string) error {
	d, err := plOpen(root)
	if err != nil {
		return err
	}
	mygo.App.WhenReady(func() { plWindow(d) })
	return mygo.App.Run()
}
func plWindow(d *plDesk) {
	mygo.NewWindow(mygo.WindowOptions{Title: "Planeo  /  Alma Legion", Width: 1500, Height: 940, MinWidth: 1040, MinHeight: 730, BackgroundColor: "#F6F7F9", Content: ui.View(d.view)})
}
func init() {
	if root := os.Getenv("ALMA_PLANEO_HOME"); root != "" {
		plLegionButton = func(c *ui.Context) {
			if plButton(c, "Planeo", nil, plMint, false) {
				if d, err := plOpen(root); err == nil {
					plWindow(d)
				}
			}
		}
	}
}
