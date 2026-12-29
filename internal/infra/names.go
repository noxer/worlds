package infra

import (
	"sort"
	"strings"

	"github.com/noxer/worlds/internal/geom"
)

// Names of settlements, made up from the seed: a first part and an ending,
// at times with a syllable between, such as "Kelbridge" or "Ashingford".
// Hand-made settlements take the "title" property of their patch.
//
// No two places share a name, because the quest log and the map tell places
// by it. There are more names than cells that can hold a settlement, so
// every cell has its own out of a shuffled list; a name is known without
// looking at the rest of the world. The country round the hand-made
// settlements was named before that, from a short list by chance; it keeps
// those names (they are in the story, and in people's heads), each for the
// place nearest to them.

// The short list. The order matters: it is part of the world.
var (
	nameStarts = []string{"Ash", "Bel", "Cor", "Dun", "El", "Fen", "Gar", "Hal", "Iver", "Kel",
		"Lan", "Mar", "Nor", "Oak", "Pen", "Rav", "Sel", "Thorn", "Wil", "Yar", "Brim", "Calder",
		"Dray", "Esk", "Fair", "Glen", "Hart", "Lind", "Moss", "Red", "Stan", "Wester"}
	nameEnds = []string{"ford", "bridge", "mouth", "ton", "by", "field", "haven", "wick",
		"stead", "bury", "dale", "port", "minster", "moor", "holt", "well", "gate", "hurst"}
)

// What the long list has besides. The order matters here too.
var (
	moreStarts = strings.Fields(`Al Arn Bar Bark Beck Ben Birch Black Blen Bram Bran Brook Bur Cam Carl Chil Clay
		Clif Cole Copper Cran Crow Dag Dar Dean Den Dor Drift Duck Ed Elm Ember Ever Farn Fern Finch Flint Fox Fros
		Gal Gild Gold Gor Grim Hag Ham Haw Hazel Heath Hel High Hol Horn Hun Ing Jar Ken King Kir Kes Lam Lark Leigh
		Lin Lock Long Lud Lyn Mal May Mel Mil Mor Mus Nether New Nut Old Or Os Otter Pad Pem Pol Quarn Ram Raven Rock
		Rose Rush Sal Sand Sax Scar Sedge Shel Sil Skel Small Stone Strat Swan Tam Tarn Thax Thrush Til Tor Tun Under
		Up Wad Wal War Weald Whit Win Wolver Wood Wren Wyn
		Ald Amber And Aspen Bake Bard Barn Bay Bell Berk Bird Bolt Bow Brack Brent Bright Brin Brock Bul Burn Chal
		Cold Cot Crag Cud Dal Dart Dove Dul Eagle East Eg Elder Fal Fel Fir Gan Gos Grey Gun Had Hat Hav Heron Hex
		Hind Hop Hud Ken Kim Lang Law Led Lil Lod Lub Mad Mark Mid Min Mun Nap Ner Nid Nor Pad Pick Plum Port Pres
		Quen Rad Red Rid Rip Rock Rom Rud Rye Sed Sher Ship Shor Skip Sna Sold Spal Spen Stam Stock Sud Sun Sut Swin
		Tad Tal Tat Ted Thet Thir Tid Tin Tod Tyn Ul Wak Walt Wan Wat Web Wel Wen West Wig Wim Wis Wit Yel Yew Youl`)
	moreEnds = strings.Fields(`den ley worth combe thorpe bourne brook cliffe cote croft don fold garth grove ham
		hill hollow lake land low marsh mere mill ness over pool ridge rigg sall set shaw side stoke stone stow thwaite
		tree tarn water way wood wold beck fell firth head hithe march nor ey`)
	nameMids = []string{"ing", "er", "s"}
)

const (
	nameMax  = 12     // letters: longer names take too much room on the map
	keptNear = 60_000 // tiles from a hand-made settlement
)

// nameList is the names of a world, shuffled: the plainest first (no
// syllable between), for the bigger places.
type nameList struct {
	plain, long []string
	kept        map[ID]string
}

// oldName is a settlement's name out of the short list.
func (in *Infra) oldName(id ID) string {
	h := geom.Hash(in.seed^salt, 0x6e616d65, int64(id.Tier), id.CX, id.CY) // "name"
	return nameStarts[h%uint64(len(nameStarts))] + nameEnds[h>>16%uint64(len(nameEnds))]
}

// makeNames makes the list of the world's names.
func (in *Infra) makeNames() {
	l := &in.names
	taken := map[string]bool{}
	for _, n := range in.reserved {
		taken[n] = true
	}
	for _, s := range in.fixed {
		taken[in.fixedName(s)] = true
	}
	// The names kept, for the nearest first.
	type old struct {
		id ID
		d  int64
	}
	near := map[ID]int64{}
	for _, f := range in.fixed {
		for _, s := range in.Near(f.X, f.Y, keptNear, Village) {
			if d, ok := near[s.ID]; s.Fixed == "" && (!ok || in.dist2(f, s) < d) {
				near[s.ID] = in.dist2(f, s)
			}
		}
	}
	olds := make([]old, 0, len(near))
	for id, d := range near {
		olds = append(olds, old{id, d})
	}
	sort.Slice(olds, func(i, j int) bool {
		if olds[i].d != olds[j].d {
			return olds[i].d < olds[j].d
		}
		return olds[i].id.less(olds[j].id)
	})
	l.kept = map[ID]string{}
	for _, o := range olds {
		if n := in.oldName(o.id); !taken[n] {
			taken[n] = true
			l.kept[o.id] = n
		}
	}
	// All the others.
	// fits says after which beginnings a syllable sounds right.
	fits := func(start, mid string) bool {
		end := start[len(start)-1]
		if strings.IndexByte("aeiouy", end) >= 0 || strings.HasSuffix(start, "er") || strings.HasSuffix(start, "el") || strings.HasSuffix(start, "en") {
			return mid == "s" && end != 's'
		}
		switch mid {
		case "s":
			return strings.IndexByte("sxhzc", end) < 0
		case "er":
			return end != 'r'
		}
		return true
	}
	add := func(to *[]string, start, mid, end string) {
		n := start + mid + end
		if len(n) > nameMax || taken[n] || clumsy(start, mid+end) || clumsy(start+mid, end) {
			return
		}
		taken[n] = true
		*to = append(*to, n)
	}
	starts, ends := append(nameStarts[:len(nameStarts):len(nameStarts)], moreStarts...), append(nameEnds[:len(nameEnds):len(nameEnds)], moreEnds...)
	for _, s := range starts {
		for _, e := range ends {
			add(&l.plain, s, "", e)
		}
	}
	for _, s := range starts {
		for _, m := range nameMids {
			if !fits(s, m) {
				continue
			}
			for _, e := range ends {
				add(&l.long, s, m, e)
			}
		}
	}
	shuffle := func(ns []string, salt2 int64) {
		for i := len(ns) - 1; i > 0; i-- {
			j := geom.Hash(in.seed^salt, 0x6e616d6573, salt2, int64(i)) % uint64(i+1) // "names"
			ns[i], ns[j] = ns[j], ns[i]
		}
	}
	shuffle(l.plain, 0)
	big := min(int(in.biggerSlots()), len(l.plain))
	l.long = append(l.long, l.plain[big:]...)
	l.plain = l.plain[:big]
	shuffle(l.long, 1)
}

// clumsy reports whether two parts don't go together: a letter three times
// over, or the same sound twice ("Woodwood", "Thornerer").
func clumsy(a, b string) bool {
	a = strings.ToLower(a)
	if strings.HasSuffix(a, b) || strings.HasPrefix(b, a) {
		return true
	}
	n := len(a)
	return n > 1 && a[n-1] == b[0] && (a[n-2] == b[0] || len(b) > 1 && b[1] == b[0]) ||
		n > 1 && len(b) > 1 && a[n-2:] == b[:2]
}

// cellsOf is the number of cells of a tier.
func (in *Infra) cellsOf(t Tier) int64 { return in.w / tierCell[t] * (in.h / tierCell[t]) }

// biggerSlots is the number of cells of the tiers bigger than villages,
// which come first in the list.
func (in *Infra) biggerSlots() int64 {
	n := int64(0)
	for t := Town; t < NumTiers; t++ {
		n += in.cellsOf(t)
	}
	return n
}

func (in *Infra) fixedName(s Settlement) string {
	if t, ok := in.titles[s.ID]; ok {
		return t
	}
	return s.Fixed
}

// Name returns the name of a settlement, one no other has. (Points of
// interest have no name of their own.)
func (in *Infra) Name(s Settlement) string {
	if s.Fixed != "" {
		return in.fixedName(s)
	}
	if s.ID.Tier < Village {
		return in.oldName(s.ID)
	}
	in.namesOnce.Do(in.makeNames)
	if n, ok := in.names.kept[s.ID]; ok {
		return n
	}
	k := s.ID.CY*(in.w/tierCell[s.ID.Tier]) + s.ID.CX
	if s.ID.Tier == Village {
		return in.names.long[k%int64(len(in.names.long))]
	}
	for t := Town; t < s.ID.Tier; t++ {
		k += in.cellsOf(t)
	}
	return in.names.plain[k%int64(len(in.names.plain))]
}
