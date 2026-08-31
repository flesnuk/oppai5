package oppai

import (
	"io"
)

// Parameters for the PPInfo function.
// All fields are optional; nil fields fall back to the corresponding
// SS defaults (no mods, 100% accuracy, full combo, no misses).
type Parameters struct {
	// N300 ... if nil it is inferred from the other counts.
	N300 *uint16
	// N100 ... if nil it defaults to 0.
	N100 *uint16
	// N50 ... if nil it defaults to 0.
	N50 *uint16
	// Misses ... if nil it defaults to 0.
	Misses *uint16
	// Combo ... if nil it defaults to maxCombo - Misses.
	Combo *uint16
	// Mods ... if nil it defaults to no mods.
	Mods *uint32
	// Acc ... if nil it is computed from the provided counts.
	// It is expected as a fraction (0.0-1.0); values above 1.0 are
	// treated as percentages.
	Acc *float64
}

// mods returns the mods value or 0 if nil.
func (p *Parameters) mods() uint32 {
	if p.Mods != nil {
		return *p.Mods
	}
	return 0
}

// n300 returns the n300 value or -1 if nil.
func (p *Parameters) n300() int {
	if p.N300 != nil {
		return int(*p.N300)
	}
	return -1
}

// n100 returns the n100 value or 0 if nil.
func (p *Parameters) n100() int {
	if p.N100 != nil {
		return int(*p.N100)
	}
	return 0
}

// n50 returns the n50 value or 0 if nil.
func (p *Parameters) n50() int {
	if p.N50 != nil {
		return int(*p.N50)
	}
	return 0
}

// misses returns the misses value or 0 if nil.
func (p *Parameters) misses() int {
	if p.Misses != nil {
		return int(*p.Misses)
	}
	return 0
}

// combo returns the combo value or -1 if nil.
func (p *Parameters) combo() int {
	if p.Combo != nil {
		return int(*p.Combo)
	}
	return -1
}

// acc returns the accuracy value or -1 if nil.
func (p *Parameters) acc() float64 {
	if p.Acc == nil {
		return -1
	}
	acc := *p.Acc
	if acc > 1.0 {
		if acc > 100.0 {
			return 1.0
		}
		acc /= 100.0
	}
	return acc
}

// PP info to return
type PP struct {
	PP     PPv2
	Stats  MapStats
	Diff   DiffCalc
	StepPP MultiAccPP
}

// PPInfo ..
func PPInfo(beatmap *Map, p *Parameters) PP {
	var pp PP
	if p != nil {
		pp = getPP(beatmap, int(p.mods()), p.n300(), p.n100(), p.n50(), p.misses(), p.combo(), p.acc())
	} else {
		pp = getPP(beatmap, 0, -1, 0, 0, 0, -1, -1)
	}
	maxcombo := pp.Diff.Beatmap.MaxCombo
	pp.Diff.Beatmap = Map{MaxCombo: maxcombo}
	return pp

}

func getPP(beatmap *Map, mods, n300, n100, n50, nmiss, combo int, acc float64) PP {

	diff := (&DiffCalc{}).calcMapWithMods(*beatmap, mods)

	pp := &PPv2{}
	pp.ppv2x(diff.Aim, diff.Speed, -1, beatmap.NSliders, beatmap.NCircles,
		len(beatmap.Objects), beatmap.Mode, mods, combo, n300, n100, n50,
		nmiss, beatmap.AR, beatmap.OD, 1, beatmap, acc)
	diff.Beatmap.MaxCombo = beatmap.MaxCombo
	//fmt.Printf("%s -  %s (%s - %s) [%s] mapped by %s\n\n",
	//	beatmap.Artist, beatmap.Title, beatmap.ArtistUnicode,
	//	beatmap.TitleUnicode, beatmap.Version, beatmap.Creator)
	//fmt.Printf("%d circles, %d sliders, %d spinners\n",
	//	beatmap.NCircles, beatmap.NSliders, beatmap.NSpinners)
	//fmt.Printf("%d/%dx\n", combo, beatmap.maxCombo())
	//fmt.Printf("%d spacing singletaps (%.4f%%)\n\n", diff.NSingles, float64(diff.NSingles)/float64(len(beatmap.Objects))*100.0)
	//fmt.Printf("%.2f stars (%.2f aim, %.2f speed)\n", diff.Total,
	//	diff.Aim, diff.Speed)
	//fmt.Printf("%.2f%%\n", pp.ComputedAccuracy.Value()*100)
	//fmt.Printf("%.2f aim pp\n%.2f speed pp\n%.2f acc pp\n\n",
	//	pp.Aim, pp.Speed, pp.Acc)
	//
	//fmt.Printf("%.2f pp\n", pp.Total)
	return PP{
		PP:     *pp,
		Stats:  *diff.mapStats,
		Diff:   diff,
		StepPP: (&PPv2{}).PPv2StepWithMods(diff.Aim, diff.Speed, beatmap, mods),
	}
}

// Parse parses the file f and returns a beatmap
func Parse(f io.Reader) *Map {
	parser := &Parser{}
	parser.Beatmap = &Map{}
	parser.Map(f)
	return parser.Beatmap
}

// Parse parses the file f and returns a beatmap with a specified number of objects parsed
func ParsebyNum(f io.Reader, objnum int) *Map {
	parser := &Parser{}
	parser.Beatmap = &Map{}
	parser.MapbyNum(f, objnum)
	return parser.Beatmap
}
