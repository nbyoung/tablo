package views

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"strings"
	"testing"

	"github.com/nbyoung/tablo/internal/derive"
	"github.com/nbyoung/tablo/internal/load"
	"github.com/nbyoung/tablo/view"
)

// The views of language 0.4.0 (design cdb0, T14), and of language 0.5.0
// (design 3d4f, T5 to T7 and T9).

// TestDelegatedSupplier: a junction the task-level field makes recursive
// states its subproject supplier at the task's key subproject, which points
// at the field in the task's file.
func TestDelegatedSupplier(t *testing.T) {
	dir := builtAt(t, "subproject-field")
	f := derived(t, load.Options{}, dir, "main", "")
	b := builder{f: f}
	file, err := os.ReadFile(filepath.Join(dir, ".tableaux", "tasks", "c100.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	delegated := 0
	for _, j := range f.Junctions("c100") {
		if !j.Delegated {
			continue
		}
		delegated++
		rows := b.suppliers(j)
		if len(rows) != 1 {
			t.Errorf("%s: %d suppliers; want the field alone", j.Gate, len(rows))
			continue
		}
		s := rows[0]
		if s.Field != "subproject" || s.Value != "sub" || s.By != "c100" || s.Key != "subproject" || s.File != ".tableaux/tasks/c100.yaml" {
			t.Errorf("%s: the supplier reads %+v", j.Gate, s)
		}
		if got := textAt(t, string(file), s.Line, s.Col); !strings.HasPrefix(got, "subproject:") {
			t.Errorf("%s: the supplier points at %q", j.Gate, got)
		}
	}
	if delegated != 8 {
		t.Errorf("c100 delegates %d gates; want 8", delegated)
	}
}

// TestNearestPerson: on review-nearest-person the default supplies b2c9's
// reviewer, the nearest person, whom the view states as e4a1's assignee, and
// a brief's source names that ancestor with the kind nearest, which the
// schema accepts and a word outside the set fails.
func TestNearestPerson(t *testing.T) {
	dir := builtAt(t, "review-nearest-person")
	f := derived(t, load.Options{}, dir, "main", "")
	b := builder{f: f}
	j := f.Junction("b2c9", "design")
	if out := b.junction(j, false); !out.ReviewerByDefault || out.Reviewer != "olive@example.org" {
		t.Errorf("b2c9's design: the reviewer %s by default %v", out.Reviewer, out.ReviewerByDefault)
	}
	var reviewer *view.Supplier
	for _, s := range b.suppliers(j) {
		if s.Field == "reviewer" {
			reviewer = &s
		}
	}
	root, err := os.ReadFile(filepath.Join(dir, ".tableaux", "tasks", "e4a1.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	if reviewer == nil || reviewer.By != "e4a1" || reviewer.Key != "assignee" || reviewer.File != ".tableaux/tasks/e4a1.yaml" ||
		!strings.HasPrefix(textAt(t, string(root), reviewer.Line, reviewer.Col), "olive@example.org") {
		t.Errorf("b2c9's design: the reviewer's supplier is %+v", reviewer)
	}
	q := Query{Task: "e4a1", Person: "bot@example.org", Level: Provenance, Brief: &BriefOf{Task: "b2c9", Gate: "release"}}
	queue := Queue(f, q)
	if queue.Brief == nil {
		t.Fatal("bot's queue holds no brief of b2c9 at release")
	}
	if r := queue.Brief.Junction.Reviewer; r.Value != "olive@example.org" || r.Source.Kind != "nearest" || r.Source.ID != "e4a1" || r.Source.Title == "" {
		t.Errorf("the brief's reviewer is %+v", r)
	}
	s := envelopeSchema(t)
	data := encoded(t, queue)
	if err := s.Validate(envelope(t, "queue", q, data)); err != nil {
		t.Errorf("the brief does not validate: %v", err)
	}
	if err := s.Validate(envelope(t, "queue", q, bytes.Replace(data, []byte(`"kind": "nearest"`), []byte(`"kind": "nobody"`), 1))); err == nil {
		t.Error("the schema accepts the source kind nobody")
	}
}

// TestCoAuthor: on the crossing's X3 and X5, pat's commits that name bot in
// Co-Authored-By:, the history's lines at detail and their model checks, and
// the task view's model checks, carry the co-author; every other line
// carries "". The views validate against the envelope's schema.
func TestCoAuthor(t *testing.T) {
	repo, hashes, _ := scripted(t, "crossing")
	f := derived(t, load.Options{}, repo, hashes["X6"], "")
	named := map[string]bool{hashes["X3"]: true, hashes["X5"]: true}
	s := envelopeSchema(t)
	q := Query{Task: "e4a1", Level: Detail}
	h := History(f, q)
	met := 0
	for _, l := range h.Lines {
		commit := l.Events[0].Commit
		want := ""
		if named[commit] {
			want = "bot@example.org"
		}
		if l.CoAuthor != want {
			t.Errorf("the line of %s at %s carries the co-author %q; want %q", l.Task.ID, commit, l.CoAuthor, want)
		}
		if l.Check != nil && l.Check.CoAuthor != want {
			t.Errorf("the check of %s at %s carries the co-author %q; want %q", l.Task.ID, commit, l.Check.CoAuthor, want)
		}
		if named[commit] && l.Check != nil {
			met++
		}
	}
	if met != 2 {
		t.Errorf("%d checks of X3 and X5; want 2", met)
	}
	if err := s.Validate(envelope(t, "history", q, encoded(t, h))); err != nil {
		t.Errorf("the history does not validate: %v", err)
	}
	for _, id := range []string{"b2c9", "d3a6"} {
		q := Query{Task: id, Level: Provenance}
		task := Task(f, q)
		for _, m := range task.Models {
			if want := map[bool]string{true: "bot@example.org"}[named[m.Commit]]; m.CoAuthor != want {
				t.Errorf("%s: the model check of %s carries %q; want %q", id, m.Commit, m.CoAuthor, want)
			}
		}
		if err := s.Validate(envelope(t, "task", q, encoded(t, task))); err != nil {
			t.Errorf("%s: the task view does not validate: %v", id, err)
		}
	}
}

// TestThirdCommand: where the trunk is determined, the history's provenance
// holds the third command of README.md#history, the merges of the trunk's
// first-parent line that bring in a task file; with no trunk it holds two.
func TestThirdCommand(t *testing.T) {
	merge := derived(t, load.Options{}, builtAt(t, "authorised-by-merge"), "main", "")
	commands := History(merge, Query{Level: Provenance}).Commands
	if len(commands) != 3 || commands[2].Text != "git log --format='%H %as %ae %s' --first-parent --merges main -- .tableaux/tasks" {
		t.Errorf("authorised-by-merge: the commands are %+v", commands)
	}
	if c := History(merge, Query{Task: "c3d4", Level: Provenance}).Commands; len(c) != 3 ||
		c[2].Text != "git log --format='%H %as %ae %s' --first-parent --merges main -- .tableaux/tasks/c3d4.yaml" {
		t.Errorf("authorised-by-merge c3d4: the commands are %+v", c)
	}
	none := derived(t, load.Options{}, builtAt(t, "trunk-undetermined"), "main", "")
	if c := History(none, Query{Level: Provenance}).Commands; len(c) != 2 {
		t.Errorf("trunk-undetermined: the commands are %+v; want two", c)
	}
}

// gateKeys returns the keys of each gate of a view's legend, by gate, each
// in byte order, from the view's JSON.
func gateKeys(t testing.TB, data []byte) [][]string {
	t.Helper()
	var doc struct {
		Legend struct {
			Gates []map[string]json.RawMessage `json:"gates"`
		} `json:"legend"`
	}
	if err := json.Unmarshal(data, &doc); err != nil {
		t.Fatal(err)
	}
	var all [][]string
	for _, g := range doc.Legend.Gates {
		keys := make([]string, 0, len(g))
		for key := range g {
			keys = append(keys, key)
		}
		sort.Strings(keys)
		all = append(all, keys)
	}
	return all
}

// TestGateConditionsLegend is 3d4f T5: on gate-conditions every gate of the
// legend carries the members its expected.yaml states and no other; in a
// copy whose version.yaml states 0.4.0 every gate carries its key, symbol,
// name and criteria alone, and writes those four keys. Both envelopes
// validate (T7).
func TestGateConditionsLegend(t *testing.T) {
	var stated []map[string]any
	for _, e := range expectations(t) {
		if e.name == "gate-conditions" {
			for _, g := range e.want["gates"].([]any) {
				stated = append(stated, g.(map[string]any))
			}
		}
	}
	if len(stated) != 4 {
		t.Fatalf("gate-conditions states %d gates", len(stated))
	}
	s := envelopeSchema(t)
	q := Query{Level: Detail}
	f := entry(t, "gate-conditions")
	gates := Gates(f, q)
	if len(gates.Legend.Gates) != len(stated) {
		t.Fatalf("the legend holds %d gates", len(gates.Legend.Gates))
	}
	data := encoded(t, gates)
	keys := gateKeys(t, data)
	for i, g := range gates.Legend.Gates {
		want := stated[i]
		if g.Key != want["key"] || g.Criteria != want["criteria"] || g.Risk != text(want["risk"]) ||
			!reflect.DeepEqual(g.Conditions, texts(want["conditions"])) || !reflect.DeepEqual(g.Guidance, texts(want["guidance"])) {
			t.Errorf("gate %d reads %+v; the corpus states %v", i, g, want)
		}
		wantKeys := []string{"criteria", "key", "name", "symbol"}
		for _, field := range []string{"risk", "conditions", "guidance"} {
			if _, ok := want[field]; ok {
				wantKeys = append(wantKeys, field)
			}
		}
		sort.Strings(wantKeys)
		if got := keys[i]; !reflect.DeepEqual(got, wantKeys) {
			t.Errorf("gate %d writes the keys %v", i, got)
		}
	}
	if err := s.Validate(envelope(t, "gates", q, data)); err != nil {
		t.Errorf("gate-conditions: the gates view does not validate: %v", err)
	}

	dir := clone(t, "gate-conditions")
	if err := os.WriteFile(filepath.Join(dir, ".tableaux", "version.yaml"), []byte("tableaux: 0.4.0\ntrunk: main\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	gitRun(t, dir, "commit", "-q", "-a", "-m", "State the language 0.4.0")
	before := Gates(derived(t, load.Options{}, dir, "main", ""), q)
	data = encoded(t, before)
	for i, g := range before.Legend.Gates {
		if g.Risk != "" || g.Conditions != nil || g.Guidance != nil || g.Criteria != stated[i]["criteria"] {
			t.Errorf("at 0.4.0 gate %d reads %+v", i, g)
		}
	}
	for i, got := range gateKeys(t, data) {
		if !reflect.DeepEqual(got, []string{"criteria", "key", "name", "symbol"}) {
			t.Errorf("at 0.4.0 gate %d writes the keys %v", i, got)
		}
	}
	if err := s.Validate(envelope(t, "gates", q, data)); err != nil {
		t.Errorf("at 0.4.0 the gates view does not validate: %v", err)
	}
}

// TestGateConditionsBrief is 3d4f T6: pat's brief of b2c9 at design on
// gate-conditions carries design's three fields in file order, and the
// second gate of every view's legend is the definition gate, defined. The
// brief validates, and the schema refuses an empty list, an empty risk and
// an item that is no string in the brief's gate and in a legend's (T7).
func TestGateConditionsBrief(t *testing.T) {
	f := entry(t, "gate-conditions")
	q := Query{Person: "pat@example.org", Level: Provenance, Brief: &BriefOf{Task: "b2c9", Gate: "design"}}
	queue := Queue(f, q)
	if queue.Brief == nil {
		t.Fatal("pat's queue holds no brief of b2c9 at design")
	}
	g := queue.Brief.Gate
	if g.Key != "design" || !strings.HasPrefix(g.Risk, "The solution does not hold") || len(g.Conditions) != 3 || len(g.Guidance) != 1 ||
		!strings.HasPrefix(g.Conditions[0], "The design models") || !strings.HasPrefix(g.Conditions[2], "The design names its sources: ") {
		t.Errorf("the brief's gate reads %+v", g)
	}
	for _, level := range []Level{Glance, Detail, Provenance} {
		for command, list := range queries(f, level) {
			for _, vq := range list {
				var doc struct {
					Legend view.Legend `json:"legend"`
				}
				if err := json.Unmarshal(encoded(t, viewOf(f, command, vq)), &doc); err != nil {
					t.Fatal(err)
				}
				if len(doc.Legend.Gates) < 2 || doc.Legend.Gates[1].Key != "defined" {
					t.Errorf("%s %s at %s: the legend's second gate is not defined", command, vq.Task, levels[level])
				}
			}
		}
	}

	s := envelopeSchema(t)
	data := encoded(t, queue)
	if err := s.Validate(envelope(t, "queue", q, data)); err != nil {
		t.Errorf("the brief does not validate: %v", err)
	}
	gq := Query{Level: Detail}
	gatesData := encoded(t, Gates(f, gq))
	for name, value := range map[string][2]any{
		"an empty list":       {"conditions", []any{}},
		"an empty risk":       {"risk", ""},
		"an item no string":   {"conditions", []any{1}},
		"an empty guidance":   {"guidance", []any{}},
		"a risk that is list": {"risk", []any{"r"}},
	} {
		for _, c := range []struct {
			command string
			q       Query
			data    []byte
			gate    func(doc map[string]any) map[string]any
		}{
			{"queue", q, data, func(doc map[string]any) map[string]any {
				return doc["brief"].(map[string]any)["gate"].(map[string]any)
			}},
			{"gates", gq, gatesData, func(doc map[string]any) map[string]any {
				return doc["legend"].(map[string]any)["gates"].([]any)[1].(map[string]any)
			}},
		} {
			var doc map[string]any
			if err := json.Unmarshal(c.data, &doc); err != nil {
				t.Fatal(err)
			}
			c.gate(doc)[value[0].(string)] = value[1]
			changed, err := json.Marshal(doc)
			if err != nil {
				t.Fatal(err)
			}
			if err := s.Validate(envelope(t, c.command, c.q, changed)); err == nil {
				t.Errorf("%s: the schema accepts %s", c.command, name)
			}
		}
	}
}

// TestGateConditionsHistory is 3d4f T9: on gate-conditions-raised the past
// at C2 reads version 0.4.0 and a design gate with no field; the views at
// before give the four gates by their criteria, and at main design's three;
// b2c9's history holds three events and none at C3; and the historical
// tableau at each ref carries that ref's legend.
func TestGateConditionsHistory(t *testing.T) {
	dir := builtAt(t, "gate-conditions-raised")
	hashes := labels(t, "gate-conditions-raised")
	main := derived(t, load.Options{}, dir, "main", "")
	before := derived(t, load.Options{}, dir, "before", "")

	past := main.At(hashes["C2"])
	if past == nil {
		t.Fatal("the pass holds no C2")
	}
	p := past.Project()
	if v := p.Version; v == nil || v.Tableaux.V != "0.4.0" {
		t.Errorf("at C2 version.yaml reads %+v", v)
	}
	for _, g := range p.Gating.Gates {
		if g.Key.V == "design" && (g.Risk.Node != nil || g.Conditions != nil || g.Guidance != nil) {
			t.Errorf("at C2 the design gate states %+v", g)
		}
	}

	// fields returns the members of language 0.5.0 that each gate carries.
	fields := func(gates []view.Gate) []string {
		var out []string
		for _, g := range gates {
			out = append(out, fmt.Sprintf("%s %t %d %d", g.Key, g.Risk != "", len(g.Conditions), len(g.Guidance)))
		}
		return out
	}
	none := []string{"undefined false 0 0", "defined false 0 0", "design false 0 0", "release false 0 0"}
	raised := []string{"undefined false 0 0", "defined false 0 0", "design true 1 1", "release false 0 0"}
	for _, c := range []struct {
		ref  string
		f    *derive.Facts
		want []string
	}{
		{"before", before, none},
		{"main", main, raised},
	} {
		if got := fields(Gates(c.f, Query{Level: Provenance}).Legend.Gates); !reflect.DeepEqual(got, c.want) {
			t.Errorf("gates at %s: %v", c.ref, got)
		}
		if got := fields(Tableau(c.f, Query{Level: Provenance, Historical: true}).Legend.Gates); !reflect.DeepEqual(got, c.want) {
			t.Errorf("the historical tableau at %s: %v", c.ref, got)
		}
	}

	h := History(main, Query{Task: "b2c9", Level: Provenance})
	events := 0
	for _, l := range h.Lines {
		for _, e := range l.Events {
			if l.Task.ID != "b2c9" || e.Subproject != nil {
				continue
			}
			events++
			if e.Commit == hashes["C3"] {
				t.Errorf("b2c9 has an event at C3: %+v", e)
			}
		}
	}
	if events != 3 {
		t.Errorf("b2c9's history holds %d events; want 3", events)
	}
}
