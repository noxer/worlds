package scene

import (
	"fmt"
	"os"
	"sort"
	"testing"

	"github.com/noxer/worlds/internal/combat"
	"github.com/noxer/worlds/internal/geom"
	"github.com/noxer/worlds/internal/world"
)

// TestBalance plays the mine's fights with the AI on both sides, many
// times, at the levels and gear the party should have by then, and prints
// how they go. It doesn't check anything; run it with BALANCE=1 when
// tuning combat.yaml.
func TestBalance(t *testing.T) {
	if os.Getenv("BALANCE") == "" {
		t.Skip("set BALANCE=1 to run")
	}
	type setup struct {
		name  string
		level int
		gear  map[string][]string
	}
	plain := map[string][]string{}
	geared := map[string][]string{"Ari": {"iron_sword", "leather_vest"}, "Bryn": {"yew_bow"}, "Cato": {"ash_spear", "leather_vest"}, "Dagny": {"iron_sword", "mail_shirt"}}
	setups := []setup{{"L2 plain", 2, plain}, {"L3 plain", 3, plain}, {"L4 plain", 4, plain}, {"L5 plain", 5, plain}, {"L3 geared", 3, geared}, {"L4 geared", 4, geared}, {"L5 geared", 5, geared}}
	maps := []world.MapID{"mine_1", "mine_2", "cave"}
	if os.Getenv("BALANCE") == "archive" { // the drowned archive, later on
		late := map[string][]string{"Ari": {"iron_sword", "lakeshell_mail"}, "Bryn": {"yew_bow", "leather_vest"},
			"Cato": {"ash_spear", "mail_shirt"}, "Dagny": {"iron_sword", "mail_shirt"}}
		setups = []setup{{"L5 geared", 5, geared}, {"L6 geared", 6, geared}, {"L6 late", 6, late}, {"L7 late", 7, late}, {"L8 late", 8, late}}
		maps = []world.MapID{"archive_1", "archive_2", "archive_3"}
	}
	if os.Getenv("BALANCE") == "gullet" { // the Gullet, after the archive
		after := map[string][]string{"Ari": {"tidesteel_blade", "warden_scale"}, "Bryn": {"yew_bow", "leather_vest"},
			"Cato": {"ash_spear", "mail_shirt"}, "Dagny": {"iron_sword", "lakeshell_mail"}}
		setups = []setup{{"L7 after", 7, after}, {"L8 after", 8, after}, {"L9 after", 9, after}, {"L10 after", 10, after}}
		maps = []world.MapID{"gullet_1", "gullet_2"}
	}
	if os.Getenv("BALANCE") == "kelmouth" { // Kelmouth and the Wolf Rocks, after the Gullet
		after := map[string][]string{"Ari": {"tidesteel_blade", "warden_scale"}, "Bryn": {"yew_bow", "callers_circlet"},
			"Cato": {"riptide_spear", "mail_shirt"}, "Dagny": {"iron_sword", "lakeshell_mail"}}
		found := map[string][]string{"Ari": {"tidesteel_blade", "warden_scale"}, "Bryn": {"yew_bow", "callers_circlet"},
			"Cato": {"riptide_spear", "lamplighters_coat"}, "Dagny": {"harpoon", "lakeshell_mail"}}
		setups = []setup{{"L10 after", 10, after}, {"L11 after", 11, after}, {"L11 found", 11, found}, {"L12 found", 12, found}}
		maps = []world.MapID{"kelmouth_1", "kelmouth_2", "wolf_rocks", "wolf_cave"}
	}
	if os.Getenv("BALANCE") == "hollow" { // the Hollow Isle, after the Wolf Rocks
		after := map[string][]string{"Ari": {"tidesteel_blade", "warden_scale"}, "Bryn": {"fogpiercer", "callers_circlet"},
			"Cato": {"riptide_spear", "lamplighters_coat"}, "Dagny": {"harpoon", "lakeshell_mail"}}
		found := map[string][]string{"Ari": {"oathkeeper", "warden_scale"}, "Bryn": {"fogpiercer", "callers_circlet"},
			"Cato": {"riptide_spear", "lamplighters_coat"}, "Dagny": {"harpoon", "ringers_mail"}}
		setups = []setup{{"L12 after", 12, after}, {"L13 after", 13, after}, {"L13 found", 13, found}, {"L14 found", 14, found}}
		maps = []world.MapID{"hollow_isle", "hollow_1", "hollow_2", "hollow_3"}
	}
	if m := os.Getenv("BALANCE_MAP"); m != "" {
		maps = []world.MapID{world.MapID(m)}
	}
	for _, m := range maps {
		h := newBattleHarness(t)
		clearFog(h.e)
		h.e.story.SetFlag("king_woken", true) // the drowned king stands up
		if os.Getenv("LULLABY") != "" {
			h.e.story.SetFlag("king_lullaby", true) // and his guard doesn't
		}
		h.npc("hollow_3_drowned_knight_1").defeated = true // who stands before him is fought first
		h.e.updateHidden()
		// The groups: each enemy and those a fight with it would gather.
		var groups [][]*NPC
		seen := map[*NPC]bool{}
		for _, n := range h.e.npcs {
			if n.enemy == "" || !n.active || n.Pos.Map.Template != m || seen[n] {
				continue
			}
			var g []*NPC
			for _, o := range h.e.npcs {
				if o.enemy != "" && o.active && o.Pos.Map == n.Pos.Map {
					if dx, dy, _ := h.w.Delta(n.Pos, o.Pos); max(geom.Abs(dx), geom.Abs(dy)) <= battleRadius {
						g = append(g, o)
						seen[o] = true
					}
				}
			}
			groups = append(groups, g)
		}
		for _, g := range groups {
			var kinds []string
			for _, n := range g {
				kinds = append(kinds, n.enemy)
			}
			sort.Strings(kinds)
			for _, su := range setups {
				wins, rounds, hpLeft, downs := 0, 0, 0, 0
				const runs = 30
				for seed := 0; seed < runs; seed++ {
					h := newBattleHarness(t)
					clearFog(h.e)
					h.e.story.SetFlag("king_woken", true)
					h.e.story.SetFlag("king_lullaby", os.Getenv("LULLABY") != "")
					h.npc("hollow_3_drowned_knight_1").defeated = true
					h.e.updateHidden()
					h.e.xp = map[string]int{}
					for _, mem := range h.e.party.Members {
						h.e.xp[mem.Name] = combat.XPFor(su.level)
						for _, it := range su.gear[mem.Name] {
							h.e.story.Give(it, 1)
							slot := h.e.items[it].Equip.Slot
							h.e.wear(mem.Name, slot, it)
						}
					}
					// The lead: a boss if there is one (so the party stands
					// on its side of any water).
					first := g[0]
					for _, n := range g {
						if h.e.combat.Combatants[n.enemy].Boss {
							first = n
						}
					}
					var lead *NPC
					for _, n := range h.e.npcs {
						if n.Name == first.Name {
							lead = n
						}
					}
					at, ok := h.standNear(lead.Pos, 4)
					if !ok {
						t.Fatalf("nowhere to stand near %s", lead.Name)
					}
					h.e.party.PlaceAll(at, world.Down)
					h.e.clock.AdvanceTicks(int64(seed) * 7919)
					b := newBattle(h.e, lead)
					if b == nil {
						t.Fatalf("no fight with %s", lead.Name)
					}
					f := b.f
					for k := 0; k < 2000 && f.Outcome() == combat.Ongoing; k++ {
						switch a := f.Next(); a.Kind {
						case combat.ActMove:
							f.Move(a.To)
						case combat.ActUse:
							f.Use(a.Ability, a.To)
						default:
							f.EndTurn()
						}
					}
					if f.Outcome() == combat.Victory {
						wins++
					} else if os.Getenv("BALANCE") == "why" && f.Outcome() == combat.Ongoing {
						for _, c := range f.Combatants() {
							if !c.Down {
								fmt.Println("   stuck:", c.Name, c.Pos, c.HP)
							}
						}
					}
					rounds += f.Round
					for _, c := range f.Combatants() {
						if c.Team == combat.Party {
							hpLeft += c.HP
							if c.Down {
								downs++
							}
						}
					}
				}
				fmt.Printf("%-7s %-40s %-10s win %3d%%  rounds %4.1f  party HP left %5.1f  down %.1f\n",
					m, groupName(kinds), su.name, wins*100/runs, float64(rounds)/runs, float64(hpLeft)/runs, float64(downs)/runs)
			}
		}
	}
}

// groupName counts the kinds in a group: "cave_spider x3, lake_horror".
func groupName(kinds []string) string {
	out := ""
	for i := 0; i < len(kinds); {
		j := i
		for j < len(kinds) && kinds[j] == kinds[i] {
			j++
		}
		if out != "" {
			out += ", "
		}
		out += kinds[i]
		if j-i > 1 {
			out += fmt.Sprintf(" x%d", j-i)
		}
		i = j
	}
	return out
}

// clearFog lifts all fog: the fights are played as if it were lit all round.
func clearFog(e *Explore) {
	e.banks = nil
	e.letFog(e.lightUp())
}
