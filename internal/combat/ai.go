package combat

import "github.com/noxer/worlds/internal/world"

// Action is one thing the AI wants the active combatant to do next.
type Action struct {
	Kind    ActionKind
	To      world.Pos // Move: where to; Use: the target's tile
	Ability AbilityID // Use
}

// ActionKind is what an Action is.
type ActionKind uint8

const (
	ActEnd ActionKind = iota
	ActMove
	ActUse
)

// Next returns what the active combatant should do next, played by the
// computer: use the ability that does the most (a kill first) from where
// it stands; otherwise move to where it can, or at least nearer the
// nearest opponent; otherwise end the turn. Call it again after carrying
// the action out, until it says ActEnd.
func (f *Fight) Next() Action {
	if f.Outcome() != Ongoing {
		return Action{}
	}
	c := f.Active()
	// From here.
	if a, ok := f.bestUse(c, c.Pos); ok {
		return a
	}
	// From somewhere reachable: the nearest such tile.
	if c.MP > 0 {
		reach, _ := f.flood(c)
		for _, r := range reach[1:] {
			if _, ok := f.bestUse(c, r.Pos); ok {
				return Action{Kind: ActMove, To: r.Pos}
			}
		}
		// Nothing to do from anywhere: close in on the nearest opponent.
		// (Only while it can still pay for something, or it would walk
		// back and forth.)
		if f.canAfford(c) {
			// By the way there (round walls), or as the crow flies when
			// no way is known.
			way := f.wayToFoes(c)
			dist := func(p world.Pos) int {
				if d, ok := way[p]; ok {
					return d
				}
				return 1<<20 + f.nearest(c, p)
			}
			best, bestD := c.Pos, dist(c.Pos)
			for _, r := range reach[1:] {
				if d := dist(r.Pos); d < bestD {
					best, bestD = r.Pos, d
				}
			}
			if best != c.Pos {
				return Action{Kind: ActMove, To: best}
			}
		}
	}
	return Action{}
}

func (f *Fight) canAfford(c *Combatant) bool {
	for _, id := range c.Abilities {
		if f.rules.Abilities[id].AP <= c.APLeft {
			return true
		}
	}
	return false
}

// alone reports whether c is the last of its team standing.
func (f *Fight) alone(c *Combatant) bool {
	for _, o := range f.cs {
		if o != c && !o.Down && o.Team == c.Team {
			return false
		}
	}
	return true
}

// bestUse picks the ability and target that score highest from a tile.
func (f *Fight) bestUse(c *Combatant, from world.Pos) (Action, bool) {
	best, bestScore := Action{}, 0
	for _, id := range c.Abilities {
		ab := f.rules.Abilities[id]
		for _, t := range f.cs {
			if t.Down || f.canUseFrom(c, from, id, t.Pos) != nil {
				continue
			}
			if ab.Ally {
				if f.alone(c) {
					continue // nobody would fight on meanwhile: that never ends
				}
				// Healing: worth what it would give back, to those hurt.
				score := 0
				for _, o := range f.cs {
					if !o.Down && o.Team == c.Team && (o == t || (ab.Area > 0 && f.Distance(o.Pos, t.Pos) <= ab.Area)) {
						score += min((ab.Heal[0]+ab.Heal[1])/2, o.MaxHP-o.HP) * 2
					}
				}
				if score >= 6 && score > bestScore { // not for a scratch
					best, bestScore = Action{Kind: ActUse, To: t.Pos, Ability: id}, score
				}
				continue
			}
			// Twice the average damage, so halves count; a kill is worth
			// a lot; a shove that only moves is worth a little.
			score := f.hitScore(c, ab, t)
			// An area hit counts everyone it lands on.
			if ab.Area > 0 {
				for _, o := range f.cs {
					if o != t && !o.Down && o.Team == t.Team && f.Distance(o.Pos, t.Pos) <= ab.Area {
						score += f.hitScore(c, ab, o)
					}
				}
			}
			if score > bestScore {
				best, bestScore = Action{Kind: ActUse, To: t.Pos, Ability: id}, score
			}
		}
	}
	return best, bestScore > 0
}

// hitScore is how much an ability landing on t is worth: twice the
// average damage, so halves count; a kill is worth a lot; a shove that only
// moves is worth a little; poison and a stun are worth a few points, on
// those they would still take.
func (f *Fight) hitScore(c *Combatant, ab Ability, t *Combatant) int {
	lo, hi := ab.Damage[0], ab.Damage[1]
	if lo > 0 {
		lo, hi = max(lo+c.Power-t.Guard, 1), max(hi+c.Power-t.Guard, 1)
	}
	score := lo + hi
	switch {
	case ab.Push > 0:
		score = 1
	case lo > 0 && lo >= t.HP:
		score += 100
	case lo > 0 && (lo+hi+1)/2 >= t.HP:
		score += 20
	}
	if ab.Poison > 0 && t.Poison == 0 && lo > 0 {
		score += 4
	}
	if ab.Stun && !t.Stunned && !t.stunGuard {
		score += 6
	}
	return score
}

// wayLimit bounds the search for the way to the opponents, in steps.
const wayLimit = 80

// wayToFoes returns, for the tiles round the opponents of c, the steps to
// the nearest of them over walkable ground (combatants don't block: they
// move).
func (f *Fight) wayToFoes(c *Combatant) map[world.Pos]int {
	dist := map[world.Pos]int{}
	var frontier []world.Pos
	for _, t := range f.cs {
		if !t.Down && t.Team != c.Team {
			dist[t.Pos] = 0
			frontier = append(frontier, t.Pos)
		}
	}
	for k := 1; k <= wayLimit && len(frontier) > 0; k++ {
		var next []world.Pos
		for _, p := range frontier {
			for _, d := range steps {
				q, ok := f.board.Offset(p, d[0], d[1])
				if !ok {
					continue
				}
				if _, seen := dist[q]; seen || !f.board.Walkable(q) {
					continue
				}
				dist[q] = k
				next = append(next, q)
			}
		}
		frontier = next
	}
	return dist
}

// nearest is the distance from p to the nearest standing opponent of c.
func (f *Fight) nearest(c *Combatant, p world.Pos) int {
	best := 1 << 30
	for _, t := range f.cs {
		if !t.Down && t.Team != c.Team {
			best = min(best, f.Distance(p, t.Pos))
		}
	}
	return best
}
