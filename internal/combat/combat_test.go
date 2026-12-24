package combat_test

import (
	"errors"
	"testing"

	"github.com/noxer/worlds/internal/combat"
	"github.com/noxer/worlds/internal/world"
)

// grid is a test board: rows of '.', '#' (a wall: no standing, no seeing
// through) and '~' (water: no standing, but see-through).
type grid []string

func at(x, y int64) world.Pos { return world.Pos{Map: world.Main, X: x, Y: y} }

func (g grid) cell(p world.Pos) byte {
	if p.Y < 0 || p.Y >= int64(len(g)) || p.X < 0 || p.X >= int64(len(g[0])) {
		return '#'
	}
	return g[p.Y][p.X]
}
func (g grid) Offset(p world.Pos, dx, dy int64) (world.Pos, bool) {
	q := at(p.X+dx, p.Y+dy)
	return q, q.Y >= 0 && q.Y < int64(len(g)) && q.X >= 0 && q.X < int64(len(g[0]))
}
func (g grid) Delta(a, b world.Pos) (int64, int64) { return b.X - a.X, b.Y - a.Y }
func (g grid) Walkable(p world.Pos) bool           { return g.cell(p) == '.' }
func (g grid) Opaque(p world.Pos) bool             { return g.cell(p) == '#' }

const rulesYAML = `
abilities:
  strike: {name: Strike, ap: 2, range: [1, 1], damage: [3, 5]}
  shot:   {name: Shot, ap: 2, range: [2, 6], sight: true, damage: [2, 4]}
  shove:  {name: Shove, ap: 1, range: [1, 1], push: 1, damage: [2, 2]}
combatants:
  hero:   {hp: 12, move: 4, ap: 3, init: 6, abilities: [strike, shove]}
  archer: {hp: 8, move: 4, ap: 3, init: 7, abilities: [shot, shove]}
  slime:  {hp: 8, move: 3, ap: 2, init: 2, abilities: [strike]}
  wisp:   {hp: 6, move: 4, ap: 2, init: 8, abilities: [shot]}
default:  {hp: 10, move: 4, ap: 3, init: 4, abilities: [strike]}
`

func rules(t *testing.T) *combat.Rules {
	t.Helper()
	r, err := combat.LoadRules([]byte(rulesYAML))
	if err != nil {
		t.Fatal(err)
	}
	return r
}

func place(r *combat.Rules, kind string, team combat.Team, x, y int64) combat.Combatant {
	c := r.Combatant(kind, kind, team)
	c.Pos = at(x, y)
	return c
}

func TestRulesAreChecked(t *testing.T) {
	for name, y := range map[string]string{
		"unknown ability": "abilities: {}\ncombatants: {a: {hp: 1, ap: 1, abilities: [nope]}}\ndefault: {hp: 1, ap: 1}",
		"no hp":           "abilities: {}\ndefault: {hp: 0, ap: 1}",
		"bad range":       "abilities: {x: {name: X, ap: 1, range: [2, 1]}}\ndefault: {hp: 1, ap: 1}",
		"free ability":    "abilities: {x: {name: X, ap: 0, range: [1, 1]}}\ndefault: {hp: 1, ap: 1}",
	} {
		if _, err := combat.LoadRules([]byte(y)); err == nil {
			t.Errorf("%s: loaded", name)
		}
	}
	r := rules(t)
	if c := r.Combatant("stranger", "Stranger", combat.Enemy); c.HP != 10 || c.MaxHP != 10 || len(c.Abilities) != 1 {
		t.Errorf("an unlisted kind gets %+v, not the default", c)
	}
}

func TestTurnOrder(t *testing.T) {
	r := rules(t)
	g := grid{"......", "......"}
	f := combat.New(r, g, 1, []combat.Combatant{
		place(r, "slime", combat.Enemy, 5, 0), place(r, "hero", combat.Party, 0, 0),
		place(r, "wisp", combat.Enemy, 5, 1), place(r, "archer", combat.Party, 0, 1),
	})
	var got []string
	for range 5 {
		c := f.Active()
		if c.MP != c.Move || c.APLeft != c.AP {
			t.Errorf("%s starts its turn with %d MP, %d AP", c.Name, c.MP, c.APLeft)
		}
		got = append(got, c.Name)
		f.EndTurn()
	}
	want := []string{"wisp", "archer", "hero", "slime", "wisp"}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("turn order %v, want %v", got, want)
		}
	}
	if f.Round != 2 {
		t.Errorf("round %d after everyone had a turn", f.Round)
	}
}

func TestMovement(t *testing.T) {
	r := rules(t)
	g := grid{
		".....",
		".##..",
		".~...",
	}
	f := combat.New(r, g, 1, []combat.Combatant{place(r, "hero", combat.Party, 0, 0), place(r, "slime", combat.Enemy, 2, 0)})
	cost := map[world.Pos]int{}
	for _, rc := range f.Reachable() {
		cost[rc.Pos] = rc.Cost
	}
	// Not through the slime, the wall or the water; 4 steps at most.
	for p, want := range map[world.Pos]int{at(0, 0): 0, at(1, 0): 1, at(0, 2): 2} {
		if c, ok := cost[p]; !ok || c != want {
			t.Errorf("%v: cost %d (%v), want %d", p, c, ok, want)
		}
	}
	for _, p := range []world.Pos{at(2, 0), at(3, 0), at(1, 1), at(1, 2), at(4, 4)} {
		if _, ok := cost[p]; ok {
			t.Errorf("%v is reachable", p)
		}
	}
	if _, err := f.Move(at(3, 0)); !errors.Is(err, combat.ErrNotReachable) {
		t.Errorf("moving past the slime: %v", err)
	}
	path, err := f.Move(at(0, 2))
	if err != nil || len(path) != 2 || path[1] != at(0, 2) || f.Active().Pos != at(0, 2) || f.Active().MP != 2 {
		t.Errorf("move: path %v, err %v, at %v with %d MP", path, err, f.Active().Pos, f.Active().MP)
	}
}

func TestSight(t *testing.T) {
	g := grid{
		"......",
		"..#...",
		"..~...",
	}
	for _, c := range []struct {
		a, b world.Pos
		want bool
	}{
		{at(0, 1), at(5, 1), false}, // the wall between
		{at(0, 2), at(5, 2), true},  // across the water
		{at(0, 0), at(5, 0), true},
		{at(1, 1), at(2, 1), true}, // nothing strictly between
		{at(0, 0), at(4, 2), false},
	} {
		if got := combat.Sight(g, c.a, c.b); got != c.want {
			t.Errorf("sight %v to %v: %v", c.a, c.b, got)
		}
		if got := combat.Sight(g, c.b, c.a); got != c.want {
			t.Errorf("sight %v to %v (the other way): %v", c.b, c.a, got)
		}
	}
}

func TestAbilities(t *testing.T) {
	r := rules(t)
	g := grid{
		".......",
		"...#...",
	}
	f := combat.New(r, g, 7, []combat.Combatant{
		place(r, "archer", combat.Party, 0, 0), place(r, "hero", combat.Party, 4, 0),
		place(r, "slime", combat.Enemy, 5, 0), place(r, "slime", combat.Enemy, 6, 1),
	})
	// The archer (first): a shot needs range 2..6 and sight.
	if got := f.Targets("shot"); len(got) != 1 || got[0] != at(5, 0) {
		t.Errorf("shot targets %v, want the slime at 5,0 (the other is 7 away)", got)
	}
	if err := f.CanUse("strike", at(5, 0)); !errors.Is(err, combat.ErrUnknown) {
		t.Errorf("the archer striking: %v", err)
	}
	res, err := f.Use("shot", at(5, 0))
	if err != nil || res.Damage < 2 || res.Damage > 4 || f.Active().APLeft != 1 {
		t.Fatalf("shot: %+v, %v, %d AP left", res, err, f.Active().APLeft)
	}
	if err := f.CanUse("shot", at(5, 0)); !errors.Is(err, combat.ErrNoAP) {
		t.Errorf("a second shot: %v", err)
	}
	f.EndTurn()
	// The hero: strike the slime next to it, then shove it away.
	if err := f.CanUse("strike", at(6, 1)); !errors.Is(err, combat.ErrRange) {
		t.Errorf("striking two steps away: %v", err)
	}
	hp := f.At(at(5, 0)).HP
	res, err = f.Use("strike", at(5, 0))
	if err != nil || res.Damage < 3 || res.Damage > 5 || f.At(at(5, 0)).HP != hp-res.Damage {
		t.Fatalf("strike: %+v, %v", res, err)
	}
	res, err = f.Use("shove", at(5, 0))
	if err != nil || !res.Pushed || res.To != at(6, 0) || res.Damage != 0 || f.At(at(6, 0)) == nil {
		t.Fatalf("shove: %+v, %v", res, err)
	}
	// No action points left, but it can still move: not spent until it has.
	if f.Spent() {
		t.Errorf("spent with %d MP left", f.Active().MP)
	}
	for _, to := range []world.Pos{at(1, 0), at(2, 0)} { // 3 steps, then 1
		if _, err := f.Move(to); err != nil {
			t.Fatal(err)
		}
	}
	if !f.Spent() {
		t.Errorf("not spent with %d MP, %d AP", f.Active().MP, f.Active().APLeft)
	}
}

func TestShoveAgainstAWallHurts(t *testing.T) {
	r := rules(t)
	g := grid{"..#"}
	f := combat.New(r, g, 1, []combat.Combatant{place(r, "hero", combat.Party, 0, 0), place(r, "slime", combat.Enemy, 1, 0)})
	res, err := f.Use("shove", at(1, 0))
	if err != nil || res.Pushed || res.Damage != 2 {
		t.Fatalf("shove against a wall: %+v, %v", res, err)
	}
}

func TestOutcomeAndDeterminism(t *testing.T) {
	r := rules(t)
	g := grid{"........", "........", "........"}
	play := func(seed uint64) (combat.Outcome, int, []int) {
		f := combat.New(r, g, seed, []combat.Combatant{
			place(r, "hero", combat.Party, 0, 1), place(r, "archer", combat.Party, 0, 0),
			place(r, "slime", combat.Enemy, 7, 1), place(r, "wisp", combat.Enemy, 7, 2),
		})
		// Everyone is played by the computer.
		for n := 0; n < 2000 && f.Outcome() == combat.Ongoing; n++ {
			switch a := f.Next(); a.Kind {
			case combat.ActMove:
				if _, err := f.Move(a.To); err != nil {
					t.Fatalf("the AI's move to %v: %v", a.To, err)
				}
			case combat.ActUse:
				if _, err := f.Use(a.Ability, a.To); err != nil {
					t.Fatalf("the AI's %s on %v: %v", a.Ability, a.To, err)
				}
			default:
				f.EndTurn()
			}
		}
		var hp []int
		for _, c := range f.Combatants() {
			hp = append(hp, c.HP)
		}
		return f.Outcome(), f.Round, hp
	}
	o1, r1, hp1 := play(42)
	o2, r2, hp2 := play(42)
	if o1 == combat.Ongoing {
		t.Fatalf("the fight never ended (round %d, hp %v)", r1, hp1)
	}
	if o1 != o2 || r1 != r2 || len(hp1) != len(hp2) {
		t.Fatalf("the same seed gave %v round %d and %v round %d", o1, r1, o2, r2)
	}
	for i := range hp1 {
		if hp1[i] != hp2[i] {
			t.Fatalf("the same seed gave hp %v and %v", hp1, hp2)
		}
	}
}

func TestAIClosesInAndStrikes(t *testing.T) {
	r := rules(t)
	g := grid{"......"}
	f := combat.New(r, g, 1, []combat.Combatant{place(r, "slime", combat.Enemy, 5, 0), place(r, "hero", combat.Party, 0, 0)})
	f.EndTurn() // the hero stands still; the slime's turn
	if f.Active().Name != "slime" {
		t.Fatalf("it is %s's turn", f.Active().Name)
	}
	a := f.Next()
	if a.Kind != combat.ActMove || a.To != at(2, 0) {
		t.Fatalf("the slime (3 moves, 5 away) does %+v, want a move to 2,0", a)
	}
	f.Move(a.To)
	if a = f.Next(); a.Kind != combat.ActEnd {
		t.Fatalf("out of reach it does %+v, want to end its turn", a)
	}
	f.EndTurn()
	f.EndTurn()
	if a = f.Next(); a.Kind != combat.ActMove || a.To != at(1, 0) {
		t.Fatalf("next turn it does %+v, want a move next to the hero", a)
	}
	f.Move(a.To)
	if a = f.Next(); a.Kind != combat.ActUse || a.Ability != "strike" || a.To != at(0, 0) {
		t.Fatalf("next to the hero it does %+v, want a strike", a)
	}
}

func TestItems(t *testing.T) {
	r := rules(t)
	g := grid{"......"}
	cs := []combat.Combatant{
		place(r, "archer", combat.Party, 0, 0), place(r, "hero", combat.Party, 1, 0),
		place(r, "hero", combat.Party, 3, 0), place(r, "slime", combat.Enemy, 5, 0),
	}
	cs[1].HP = 4
	cs[2].HP, cs[2].Down = 0, true
	f := combat.New(r, g, 3, cs)
	if f.Active().Kind != "archer" {
		t.Fatalf("%s first", f.Active().Name)
	}
	cake := combat.Treatment{Name: "Cake", Heal: 5}
	salts := combat.Treatment{Name: "Salts", Heal: 3, Revive: true}
	if got := f.Patients(cake); len(got) != 1 || got[0] != at(1, 0) {
		t.Errorf("cake patients %v, want the hurt hero next to the archer", got)
	}
	if err := f.CanTreat(cake, at(0, 0)); !errors.Is(err, combat.ErrFit) {
		t.Errorf("cake for the archer at full health: %v", err)
	}
	if err := f.CanTreat(salts, at(1, 0)); !errors.Is(err, combat.ErrStanding) {
		t.Errorf("salts for someone standing: %v", err)
	}
	if err := f.CanTreat(cake, at(5, 0)); !errors.Is(err, combat.ErrRange) {
		t.Errorf("cake for the slime: %v", err)
	}
	res, err := f.Treat(cake, at(1, 0))
	if err != nil || res.Healed != 5 || f.At(at(1, 0)).HP != 9 || f.Active().APLeft != 2 {
		t.Fatalf("cake: %+v, %v", res, err)
	}
	if s := f.String(res); s != "archer: Cake for hero, 5 HP back." {
		t.Errorf("log %q", s)
	}
	// The fallen hero is two steps away: walk up, then revive.
	if err := f.CanTreat(salts, at(3, 0)); !errors.Is(err, combat.ErrRange) {
		t.Errorf("salts from afar: %v", err)
	}
	f.EndTurn() // the healed hero: walks up and revives the other
	if _, err := f.Move(at(2, 0)); err != nil {
		t.Fatal(err)
	}
	res, err = f.Treat(salts, at(3, 0))
	if err != nil || !res.Revived || res.Healed != 3 || f.At(at(3, 0)) == nil || f.At(at(3, 0)).HP != 3 {
		t.Fatalf("salts: %+v, %v", res, err)
	}
	if s := f.String(res); s != "hero: Salts for hero, back on their feet, 3 HP back." {
		t.Errorf("log %q", s)
	}
}

func TestLevels(t *testing.T) {
	for _, c := range []struct{ xp, level int }{{0, 1}, {9, 1}, {10, 2}, {29, 2}, {30, 3}, {60, 4}, {100, 5}} {
		if got := combat.LevelAt(c.xp); got != c.level {
			t.Errorf("%d XP: level %d, want %d", c.xp, got, c.level)
		}
	}
	r, err := combat.LoadRules([]byte(rulesYAML + "\n" + `
`))
	if err != nil {
		t.Fatal(err)
	}
	r.Combatants["hero"] = func() combat.Stats { s := r.Combatants["hero"]; s.Growth.HP = 3; return s }()
	c := r.AtLevel(r.Combatant("hero", "hero", combat.Party), 4)
	if c.MaxHP != 12+9 || c.HP != c.MaxHP || c.Power != 2 {
		t.Errorf("hero at level 4: %d/%d HP, power %d", c.HP, c.MaxHP, c.Power)
	}
	// Power adds to every hit.
	g := grid{".."}
	c.Pos = at(0, 0)
	f := combat.New(r, g, 1, []combat.Combatant{c, place(r, "slime", combat.Enemy, 1, 0)})
	res, err := f.Use("strike", at(1, 0))
	if err != nil || res.Damage < 5 || res.Damage > 7 {
		t.Errorf("a strike with power 2: %+v, %v", res, err)
	}
}

func TestGuard(t *testing.T) {
	r := rules(t)
	g := grid{".."}
	hero, slime := place(r, "hero", combat.Party, 0, 0), place(r, "slime", combat.Enemy, 1, 0)
	slime.Guard = 10
	f := combat.New(r, g, 1, []combat.Combatant{hero, slime})
	res, err := f.Use("strike", at(1, 0))
	if err != nil || res.Damage != 1 {
		t.Errorf("a strike on guard 10: %+v, %v (want 1 damage)", res, err)
	}
}

const tricksYAML = `
abilities:
  fang:  {name: Fang, ap: 1, range: [1, 1], damage: [2, 2], poison: 2}
  web:   {name: Web, ap: 1, range: [1, 3], damage: [0, 0], stun: true}
  sweep: {name: Sweep, ap: 2, range: [1, 1], damage: [3, 3], area: 1}
  strike: {name: Strike, ap: 2, range: [1, 1], damage: [3, 5]}
combatants:
  spider: {hp: 10, move: 3, ap: 3, init: 9, abilities: [fang, web]}
  horror: {hp: 30, move: 3, ap: 3, init: 9, abilities: [sweep], guard: 1}
  hero:   {hp: 12, move: 4, ap: 3, init: 5, abilities: [strike]}
default:  {hp: 10, move: 4, ap: 3, init: 4, abilities: [strike]}
`

func TestPoisonStunArea(t *testing.T) {
	r, err := combat.LoadRules([]byte(tricksYAML))
	if err != nil {
		t.Fatal(err)
	}
	g := grid{"......", "......"}
	f := combat.New(r, g, 1, []combat.Combatant{
		place(r, "spider", combat.Enemy, 0, 0), place(r, "hero", combat.Party, 1, 0), place(r, "hero", combat.Party, 1, 1),
	})
	hero := f.At(at(1, 0))
	// The spider bites (poison) and webs (stun) the hero.
	res, err := f.Use("fang", at(1, 0))
	if err != nil || !res.Poisoned || hero.Poison != 2 || hero.HP != 10 {
		t.Fatalf("fang: %+v, %v, hero %+v", res, err, hero)
	}
	res, err = f.Use("web", at(1, 0))
	if err != nil || !res.Stunned || !hero.Stunned || res.Damage != 0 {
		t.Fatalf("web: %+v, %v", res, err)
	}
	f.EndTurn()
	// The hero's turn: poison bites, the stun takes it; the other hero goes.
	notes := f.TakeNotes()
	if len(notes) != 2 || notes[0].Damage != combat.PoisonDamage || hero.HP != 8 || hero.Stunned {
		t.Fatalf("notes %+v, hero %+v", notes, hero)
	}
	if f.Active().Pos != at(1, 1) {
		t.Fatalf("%v's turn, want the second hero's", f.Active().Pos)
	}
	f.EndTurn() // back to the spider: it can't stun the hero again at once
	if f.Active().Kind != "spider" {
		t.Fatalf("%s's turn", f.Active().Name)
	}
	if res, _ = f.Use("web", at(1, 0)); res.Stunned {
		t.Error("stunned twice in a row")
	}
	f.EndTurn()
	notes = f.TakeNotes()
	if len(notes) != 1 || hero.Poison != 0 || f.Active() != hero {
		t.Fatalf("second poisoned turn: notes %+v, hero %+v, active %s", notes, hero, f.Active().Name)
	}

	// An area hit lands on everyone next to the target, through guard.
	g2 := grid{"....", "...."}
	f = combat.New(r, g2, 1, []combat.Combatant{
		place(r, "horror", combat.Enemy, 0, 0), place(r, "hero", combat.Party, 1, 0), place(r, "hero", combat.Party, 2, 0),
		place(r, "hero", combat.Party, 1, 1), place(r, "hero", combat.Party, 3, 1),
	})
	res, err = f.Use("sweep", at(1, 0))
	if err != nil || res.Damage != 3 || len(res.Others) != 2 {
		t.Fatalf("sweep: %+v, %v", res, err)
	}
	if far := f.At(at(3, 1)); far.HP != far.MaxHP {
		t.Error("the sweep reached two steps away")
	}
	// Guard: the horror takes one less.
	f.EndTurn()
	hp := f.At(at(0, 0)).HP
	res, _ = f.Use("strike", at(0, 0))
	if hp-f.At(at(0, 0)).HP != res.Damage || res.Damage < 2 || res.Damage > 4 {
		t.Errorf("a strike on guard 1: %+v", res)
	}
}

func TestCure(t *testing.T) {
	r, err := combat.LoadRules([]byte(tricksYAML))
	if err != nil {
		t.Fatal(err)
	}
	g := grid{"...."}
	cs := []combat.Combatant{place(r, "hero", combat.Party, 0, 0), place(r, "spider", combat.Enemy, 3, 0)}
	cs[0].Poison = 3
	cs[0].Init = 20
	f := combat.New(r, g, 1, cs)
	// The poison bit as the hero's turn began.
	if hero := f.Active(); hero.HP != hero.MaxHP-combat.PoisonDamage || hero.Poison != 2 {
		t.Fatalf("hero %+v", hero)
	}
	antidote := combat.Treatment{Name: "Antidote", Cure: true}
	res, err := f.Treat(antidote, at(0, 0))
	if err != nil || !res.Cured || f.Active().Poison != 0 {
		t.Fatalf("antidote: %+v, %v", res, err)
	}
	f.Active().HP = f.Active().MaxHP
	if err := f.CanTreat(antidote, at(0, 0)); err == nil {
		t.Error("an antidote on someone neither hurt nor poisoned")
	}
}

func TestAllyAbilitiesAndLearning(t *testing.T) {
	r, err := combat.LoadRules([]byte(`
abilities:
  strike: {name: Strike, ap: 2, range: [1, 1], damage: [3, 5]}
  mend:   {name: Mend, ap: 2, range: [0, 1], ally: true, heal: [4, 4]}
  rally:  {name: Rally, ap: 3, range: [0, 0], ally: true, heal: [2, 2], area: 2}
combatants:
  healer: {hp: 10, move: 4, ap: 3, init: 9, abilities: [strike], learn: {3: [mend], 5: [rally]}}
  hero:   {hp: 12, move: 4, ap: 3, init: 5, abilities: [strike]}
  slime:  {hp: 8, move: 3, ap: 2, init: 2, abilities: [strike]}
default:  {hp: 10, move: 4, ap: 3, init: 4, abilities: [strike]}
`))
	if err != nil {
		t.Fatal(err)
	}
	h2 := r.AtLevel(r.Combatant("healer", "healer", combat.Party), 2)
	h5 := r.AtLevel(r.Combatant("healer", "healer", combat.Party), 5)
	if len(h2.Abilities) != 1 || len(h5.Abilities) != 3 {
		t.Fatalf("abilities at 2: %v, at 5: %v", h2.Abilities, h5.Abilities)
	}
	h5.Pos = at(0, 0)
	hero := place(r, "hero", combat.Party, 1, 0)
	hero.HP = 5
	g := grid{"......"}
	f := combat.New(r, g, 1, []combat.Combatant{h5, hero, place(r, "slime", combat.Enemy, 5, 0)})
	if err := f.CanUse("mend", at(5, 0)); err == nil {
		t.Error("mending the slime")
	}
	if err := f.CanUse("mend", at(0, 0)); err == nil {
		t.Error("mending oneself at full health")
	}
	if got := f.Targets("mend"); len(got) != 1 || got[0] != at(1, 0) {
		t.Errorf("mend targets %v", got)
	}
	// The AI heals the hurt friend.
	if a := f.Next(); a.Kind != combat.ActUse || a.Ability != "mend" || a.To != at(1, 0) {
		t.Fatalf("the AI does %+v", a)
	}
	res, err := f.Use("mend", at(1, 0))
	if err != nil || res.Healed != 4 || f.At(at(1, 0)).HP != 9 {
		t.Fatalf("mend: %+v, %v", res, err)
	}
	if s := f.String(res); s != "healer: Mend on hero, 4 HP back." {
		t.Errorf("log %q", s)
	}
	f.EndTurn()
	f.EndTurn() // the slime
	f.EndTurn() // back to the healer, AP again
	res, err = f.Use("rally", at(0, 0))
	if err != nil || len(res.Others) != 1 || f.At(at(1, 0)).HP != 11 {
		t.Fatalf("rally: %+v, %v, hero %d", res, err, f.At(at(1, 0)).HP)
	}
}

// TestAloneNobodyMends: the last of a team fights on instead of healing
// itself, which could go on for ever.
func TestAloneNobodyMends(t *testing.T) {
	r, err := combat.LoadRules([]byte(`
abilities:
  strike: {name: Strike, ap: 2, range: [1, 1], damage: [1, 1]}
  mend:   {name: Mend, ap: 2, range: [0, 1], ally: true, heal: [9, 9]}
combatants:
  healer: {hp: 30, move: 4, ap: 2, init: 9, abilities: [strike, mend]}
default:  {hp: 30, move: 4, ap: 2, init: 4, abilities: [strike]}
`))
	if err != nil {
		t.Fatal(err)
	}
	for _, alone := range []bool{true, false} {
		c := place(r, "healer", combat.Party, 1, 1)
		c.HP = 5
		cs := []combat.Combatant{c, place(r, "slime", combat.Enemy, 2, 1)}
		if !alone {
			cs = append(cs, place(r, "friend", combat.Party, 1, 2))
		}
		f := combat.New(r, grid{"....", "....", "...."}, 1, cs)
		if a := f.Next(); (a.Ability == "strike") != alone {
			t.Errorf("alone %v: %+v", alone, a)
		}
	}
}

const lateYAML = `
abilities:
  strike:  {name: Strike, ap: 2, range: [1, 1], damage: [4, 4]}
  cleave:  {name: Cleave, ap: 3, range: [1, 1], damage: [4, 4], area: 1}
  slam:    {name: Slam, ap: 3, range: [1, 1], damage: [4, 4], area: 1, stun: true, replaces: cleave}
  callout: {name: Call out, ap: 1, range: [1, 6], damage: [0, 0], expose: 2}
  wall:    {name: Shield wall, ap: 2, range: [0, 0], ally: true, area: 1, shield: 3}
  onward:  {name: Onward, ap: 2, range: [1, 4], ally: true, quicken: 2}
  haul:    {name: Haul in, ap: 2, range: [2, 4], damage: [4, 4], pull: 3}
  bind:    {name: Bind, ap: 3, range: [0, 2], ally: true, heal: [6, 6], cure: true}
combatants:
  leader: {hp: 30, move: 4, ap: 3, init: 9, abilities: [strike, callout, wall, onward, haul, bind]}
  friend: {hp: 30, move: 4, ap: 3, init: 8, abilities: [strike, cleave], learn: {2: [slam]}}
  foe:    {hp: 60, move: 4, ap: 3, init: 2, abilities: [strike], guard: 1}
default:  {hp: 10, move: 4, ap: 3, init: 4, abilities: [strike]}
`

// TestLateAbilities: calling out, shielding, an extra go, hauling in, a
// cure, and an ability that takes another's place.
func TestLateAbilities(t *testing.T) {
	r, err := combat.LoadRules([]byte(lateYAML))
	if err != nil {
		t.Fatal(err)
	}
	if got := r.AtLevel(r.Combatant("friend", "friend", combat.Party), 2).Abilities; len(got) != 2 || got[1] != "slam" {
		t.Fatalf("a slam doesn't take the cleave's place: %v", got)
	}
	start := func(foeX, foeY int64) (f *combat.Fight, lead, friend, foe *combat.Combatant) {
		f = combat.New(r, grid{".......", "......."}, 1, []combat.Combatant{
			place(r, "leader", combat.Party, 0, 0), place(r, "friend", combat.Party, 1, 0), place(r, "foe", combat.Enemy, foeX, foeY)})
		cs := f.Combatants()
		return f, cs[0], cs[1], cs[2]
	}
	use := func(f *combat.Fight, id combat.AbilityID, x, y int64) combat.Result {
		t.Helper()
		res, err := f.Use(id, at(x, y))
		if err != nil {
			t.Fatalf("%s: %v", id, err)
		}
		return res
	}

	// Called out: 2 more on every hit, until the leader's next turn.
	f, _, _, foe := start(2, 0)
	if s := f.String(use(f, "callout", 2, 0)); s != "leader: Call out on foe, wide open." {
		t.Errorf("log %q", s)
	}
	f.EndTurn()
	if d := use(f, "strike", 2, 0).Damage; d != 5 {
		t.Errorf("a strike on the exposed foe (guard 1) does %d, want 5", d)
	}
	f.EndTurn()
	if f.EndTurn(); foe.Exposed != 0 {
		t.Error("still exposed on the leader's next turn")
	}

	// The wall: 3 less on those beside the leader, until the same.
	f, lead, friend, _ := start(2, 0)
	if res := use(f, "wall", 0, 0); !res.Shielded || len(res.Others) != 1 || friend.Shield != 3 {
		t.Fatalf("wall: %+v", res)
	}
	f.EndTurn()
	f.EndTurn()
	if d := use(f, "strike", 1, 0).Damage; d != 1 {
		t.Errorf("a strike on the shielded friend does %d, want 1", d)
	}
	if f.EndTurn(); lead.Shield != 0 || friend.Shield != 0 {
		t.Error("the wall still stands on the leader's next turn")
	}

	// Onward: 2 action points more, once.
	use(f, "onward", 1, 0)
	if err := f.CanUse("onward", at(0, 0)); err == nil {
		t.Error("urging oneself on")
	}
	if f.EndTurn(); friend.APLeft != 5 {
		t.Errorf("the friend has %d AP, want 5", friend.APLeft)
	}
	f.EndTurn()
	f.EndTurn()
	if f.EndTurn(); friend.APLeft != 3 {
		t.Errorf("the turn after, the friend has %d AP, want 3", friend.APLeft)
	}

	// Hauled in: up to the leader, hurt.
	f, _, _, foe = start(3, 1)
	if res := use(f, "haul", 3, 1); !res.Pulled || res.From != at(3, 1) || foe.Pos != at(0, 1) || res.Damage != 3 {
		t.Errorf("haul: %+v, the foe at %v", res, foe.Pos)
	}

	// Round a friend in the way: (2, 1) goes up past the friend on (1, 1)
	// and then along.
	f, _, _, foe = start(2, 1)
	f.Combatants()[1].Pos = at(1, 1)
	if use(f, "haul", 2, 1); foe.Pos != at(1, 0) {
		t.Errorf("hauled round a friend to %v", foe.Pos)
	}

	// Binding ends poison, on someone in full health as well.
	f, _, friend, _ = start(6, 1)
	friend.Poison = 3
	if res := use(f, "bind", 1, 0); !res.Cured || friend.Poison != 0 {
		t.Errorf("bind: %+v", res)
	}
}

// TestHealerWalksOn: a healer with a scratch doesn't stop to mend itself
// (it may be standing in everyone's way).
func TestHealerWalksOn(t *testing.T) {
	r, err := combat.LoadRules([]byte(lateYAML))
	if err != nil {
		t.Fatal(err)
	}
	lead := place(r, "leader", combat.Party, 0, 0)
	lead.HP -= 5
	lead.Abilities = []combat.AbilityID{"strike", "bind"}
	f := combat.New(r, grid{"............", "............"}, 1, []combat.Combatant{lead, place(r, "foe", combat.Enemy, 11, 0), place(r, "friend", combat.Party, 0, 1)})
	if a := f.Next(); a.Kind != combat.ActMove {
		t.Errorf("the healer does %+v", a)
	}
}
