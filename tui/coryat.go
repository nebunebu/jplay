package tui

import "jplay/game"

// coryatTiers rate a full-game home Coryat at modern (post-2001) clue values,
// where a full board is worth $54,000. Anchors: ~$25k is the commonly cited
// at-home average of people who make the show, ~$30k what prospective
// contestants aim for (r/Jeopardy consensus). Other tiers are interpolated.
var coryatTiers = []struct {
	min  int
	name string
}{
	{35000, "Elite"},
	{30000, "Champion-caliber"},
	{25000, "Contestant-caliber"},
	{20000, "Strong home player"},
	{15000, "Solid home player"},
}

// coryatRating names the tier for a home Coryat score. scale is the clue
// value multiplier relative to modern boards (2 for pre-2001 half-value games).
func coryatRating(score int, scale float64) string {
	for _, t := range coryatTiers {
		if float64(score)*scale >= float64(t.min) {
			return t.name
		}
	}
	return "Casual viewer"
}

// coryatScale returns 1000 / the top clue value of round 1 (1 for modern
// boards, 2 for $100–$500 boards). Defaults to 1 when unknown.
func coryatScale(g *game.Game) float64 {
	top := 0
	if len(g.Rounds) > 0 {
		for _, cat := range g.Rounds[0].Categories {
			for _, c := range cat.Clues {
				if c != nil && !c.DailyDouble && c.Value > top {
					top = c.Value
				}
			}
		}
	}
	if top <= 0 || top >= 1000 {
		return 1
	}
	return 1000 / float64(top)
}
