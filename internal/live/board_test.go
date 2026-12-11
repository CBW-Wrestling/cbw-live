package live

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	"cbwlive/internal/arena"
	"cbwlive/internal/mercure"
)

// fakeSource é um servidor de competição fictício com um evento "1" e um tapete.
type fakeSource struct {
	mu     sync.Mutex
	mat    string
	fights []string
	down   bool
	reads  int
}

func (f *fakeSource) set(fn func()) { f.mu.Lock(); defer f.mu.Unlock(); fn() }

func (f *fakeSource) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.down {
		http.Error(w, "fora", http.StatusInternalServerError)
		return
	}
	switch {
	case strings.HasSuffix(r.URL.Path, "/token"):
		fmt.Fprint(w, `{"access_token":"t","expires_in":3600}`)
	case strings.HasSuffix(r.URL.Path, "/sport-event"):
		f.reads++
		fmt.Fprintf(w, `{"events":[{"id":"1","name":"E","mats":[{"id":"1","name":%q}]}]}`, f.mat)
	default:
		var list []string
		for _, id := range f.fights {
			list = append(list, fmt.Sprintf(`{"id":%q,"fightNumber":1}`, id))
		}
		fmt.Fprintf(w, `{"fights":[%s]}`, strings.Join(list, ","))
	}
}

type env struct {
	s            *Syncer
	arena, teams *fakeSource
	published    map[string][]string
	mu           sync.Mutex
}

func newEnv(t *testing.T) *env {
	t.Helper()
	e := &env{
		arena:     &fakeSource{mat: "A", fights: []string{"a1", "a2"}},
		teams:     &fakeSource{mat: "a ", fights: []string{"t1", "t2"}},
		published: map[string][]string{},
	}
	serve := func(h http.Handler) string {
		srv := httptest.NewServer(h)
		t.Cleanup(srv.Close)
		return srv.URL
	}
	hub := serve(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			return
		}
		r.ParseForm()
		e.mu.Lock()
		defer e.mu.Unlock()
		e.published[r.PostForm.Get("topic")] = append(e.published[r.PostForm.Get("topic")], r.PostForm.Get("data"))
	}))
	e.s = NewSyncer(arena.New(serve(e.arena), "i", "s", "k"), mercure.NewHub(hub, "k"), NewStore(), "", 0, nil)
	e.s.Teams = arena.New(serve(e.teams), "i", "s", "k")
	t.Cleanup(e.s.Close)
	e.s.sync(context.Background())
	return e
}

// view resume o quadro da área A: "arena:a1,a2|teams:t1,t2".
func (e *env) view() string {
	b := e.s.Boards([]string{"A"})[0]
	var out []string
	for _, block := range append([]BoardBlock{b.Current}, b.Later...) {
		var ids []string
		for _, f := range block.Fights {
			ids = append(ids, f.ID)
		}
		out = append(out, block.Source+":"+strings.Join(ids, ","))
	}
	return strings.Join(out, "|")
}

func (e *env) want(t *testing.T, view string) {
	t.Helper()
	if got := e.view(); got != view {
		t.Fatalf("quadro = %q, quero %q", got, view)
	}
}

func (e *env) timing(f *timingFeed, msgs ...string) {
	for _, m := range msgs {
		f.handle(context.Background(), m)
	}
}

// mch monta a mensagem de luta carregada, com os campos que o feed lê.
func mch(fight, event string) string {
	a := make([]string, 15)
	a[0], a[3], a[8], a[14] = "1", "A", fight, event
	return "evt;mch;" + strings.Join(a, ";")
}

func TestTwoSourcesSameArea(t *testing.T) {
	e := newEnv(t)
	keys := map[string]string{}
	for _, m := range e.s.Store.All() {
		keys[Key(m.EventID, m.MatName)] = m.Source
	}
	if len(keys) != 2 || keys["1/A"] != "" || keys["teams:1/a "] != SourceTeams {
		t.Fatalf("chaves: %v", keys)
	}
	if bs := e.s.Boards(nil); len(bs) != 1 || bs[0].Mat != "A" {
		t.Fatalf("\"a \" e \"A\" são a mesma área: %+v", bs)
	}
	e.s.registerArea("Mat A", "")
	if areaID("Mat A") == areaID("A") {
		t.Fatal("\"Mat A\" é outra área")
	}
}

func TestSourceFailureKeepsLastState(t *testing.T) {
	e := newEnv(t)
	// sem isto as duas fontes empatam e a primeira a responder fica como ativa
	e.s.ingestLive(context.Background(), "1", "A", json.RawMessage(`{"message":{}}`), time.Now())
	e.teams.set(func() { e.teams.down = true })
	e.arena.set(func() { e.arena.fights = []string{"a2", "a1"} })
	e.s.sync(context.Background())
	e.want(t, "arena:a2,a1|teams:t1,t2")
}

func TestOnlySourceWithFightsIsActive(t *testing.T) {
	e := newEnv(t)
	e.s.ingestLive(context.Background(), "1", "A", json.RawMessage(`{"message":{}}`), time.Now())
	e.arena.set(func() { e.arena.fights = nil })
	e.s.sync(context.Background())
	if st, _ := e.s.ActiveArea("A"); st.Source != SourceTeams {
		t.Fatalf("ativo = %q", st.EventID)
	}
	e.want(t, "teams:t1,t2")
}

func TestLoadedFightPicksSourceAndFinishedLeaves(t *testing.T) {
	e := newEnv(t)
	f := &timingFeed{s: e.s, addr: "x:9696"}
	e.timing(f, mch("a1", "1"))
	e.want(t, "arena:a1,a2|teams:t1,t2")
	e.timing(f, mch("t2", "1")) // luta do cbw-teams: a fonte ativa troca
	e.want(t, "teams:t2,t1|arena:a1,a2")
	if b := e.s.Boards([]string{"a"})[0]; b.LiveFightID != "t2" {
		t.Fatalf("liveFightId = %q", b.LiveFightID)
	}

	e.timing(f, mch("a1", "1"), "evt;wt1;UM(AAA);wt2;DOIS(BBB)", "evt;wmh;UM")
	e.want(t, "arena:a1,a2|teams:t1,t2") // só o nome ainda não encerra
	e.timing(f, "evt;wmh;UM;5-0VFA")
	e.want(t, "arena:a2|teams:t1,t2") // sai antes da aprovação no servidor
	e.s.sync(context.Background())
	e.want(t, "arena:a2|teams:t1,t2")
	e.timing(f, mch("a1", "1")) // carregada de novo
	e.want(t, "arena:a1,a2|teams:t1,t2")

	e.timing(f, "evt;wmh;UM;5-0VFA")
	e.arena.set(func() { e.arena.fights = []string{"a2"} }) // resultado lançado
	e.s.sync(context.Background())
	if len(e.s.finished) != 0 {
		t.Fatalf("marca não saiu: %v", e.s.finished)
	}

	f.unbind() // sem Timing: primeira da fila, sem placar
	if b := e.s.Boards([]string{"A"})[0]; b.LiveFightID != "" {
		t.Fatalf("liveFightId = %q", b.LiveFightID)
	}
}

func TestFinishedFromMercure(t *testing.T) {
	e := newEnv(t)
	live := func(detail string) {
		e.s.ingestLive(context.Background(), "1", "A", json.RawMessage(`{"message":{"id":"a1"`+detail+`}}`), time.Now())
	}
	live(`,"detail":{"winner":"X","victory":"VFA"}`)
	e.want(t, "arena:a2|teams:t1,t2")
	live(``) // resultado desfeito na mesa
	e.want(t, "arena:a1,a2|teams:t1,t2")
}

func TestReorderPublishesBoard(t *testing.T) {
	e := newEnv(t)
	n := len(e.published["cbw/board/A"])
	e.s.sync(context.Background())
	if len(e.published["cbw/board/A"]) != n {
		t.Fatal("sem mudança não publica")
	}
	e.arena.set(func() { e.arena.fights = []string{"a2", "a1"} })
	e.s.sync(context.Background())
	got := e.published["cbw/board/A"]
	if len(got) != n+1 || !strings.Contains(got[n], `"fights":[{"id":"a2"`) {
		t.Fatalf("publicações: %v", got)
	}
}

// A fixture do Arena e o formato do cbw-teams geram as mesmas partes.
func TestBoardFightBothSources(t *testing.T) {
	b, err := os.Open("../arena/testdata/open_fights.json")
	if err != nil {
		t.Fatal(err)
	}
	defer b.Close()
	raw, _ := io.ReadAll(b)
	var r struct{ Fights []json.RawMessage }
	json.Unmarshal(raw, &r)
	clubs := map[string]string{"81": "SESI"}
	got, ok := boardFight(r.Fights[0], clubs)
	teams, _ := boardFight(json.RawMessage(`{"id":"00000000-0000-0000-0000-000000000106","fightNumber":106,
		"sportAlternateName":"FS","weightCategoryName":"65 kg","audienceName":"Seniors",
		"fighter1DisplayName":"SILVA J.","fighter2DisplayName":"SOUZA P.",
		"team1AlternateName":"81","team2AlternateName":"84"}`), clubs)
	want := BoardFight{ID: "00000000-0000-0000-0000-000000000106", Number: "106", Style: "FS", Weight: "65 kg",
		Class: "Seniors", Home: BoardAthlete{"SILVA J.", "SESI"}, Away: BoardAthlete{"SOUZA P.", "84"}}
	if !ok || got != want || teams != want {
		t.Fatalf("arena %+v\nteams %+v", got, teams)
	}
	empty, _ := boardFight(json.RawMessage(`{"id":"1","fighter1FullName":"Um"}`), nil)
	if empty.Home != (BoardAthlete{Name: "Um"}) || empty.Number != "" {
		t.Fatalf("%+v", empty)
	}
}

// Uma releitura pedida (webhook) lê as duas fontes.
func TestTriggerReadsBothSources(t *testing.T) {
	e := newEnv(t)
	reads := func() (a, b int) {
		e.arena.set(func() { a = e.arena.reads })
		e.teams.set(func() { b = e.teams.reads })
		return
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	e.s.Trigger()
	go e.s.Run(ctx) // sync inicial + o pedido
	for deadline := time.Now().Add(3 * time.Second); ; time.Sleep(20 * time.Millisecond) {
		if a, b := reads(); a >= 3 && b >= 3 {
			return
		} else if time.Now().After(deadline) {
			t.Fatalf("leituras: arena %d, teams %d", a, b)
		}
	}
}
