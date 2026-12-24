package sim

// AutoMode is how much a management area runs by itself.
type AutoMode uint8

const (
	Manual    AutoMode = iota // nothing happens without player orders
	Advised                   // the game proposes, the player confirms
	Automatic                 // the game acts under the policy

	numAutoModes
)

var autoModeNames = [...]string{"manual", "advised", "automatic"}

func (m AutoMode) String() string { return autoModeNames[m] }

// maxAutoBuild is the longest automation spends on one facility.
const maxAutoBuild = 50 * 365.25 // days

// crowded is the share of a habitat's room in use above which automation
// builds more.
const crowded = 0.9

// automate runs the daily construction automation for colony c: one
// facility at a time, when nothing else is queued.
func (w *World) automate(c *Colony) {
	if c.Construction == Manual || c.Uprising != nil {
		return
	}
	c.Proposals = c.Proposals[:0]
	t, ok := w.chooseBuild(c)
	switch {
	case !ok:
	case c.Construction == Advised:
		c.Proposals = append(c.Proposals, BuildItem{Type: t})
	default:
		c.Queue = append(c.Queue, BuildItem{Type: t})
		w.event(EventAutoBuild, c.ID, true, "%s: queued %v", c.Name, t)
	}
}

// chooseBuild returns the first facility automation wants at colony c, if
// any. It never builds automated factories and research labs, which can rise
// up, nor fortresses, lasers and terraformers: those are the player's.
func (w *World) chooseBuild(c *Colony) (FacilityType, bool) {
	if len(c.Queue) > 0 {
		return 0, false
	}
	relay, short := w.relayWanted(c)
	for _, x := range []struct {
		t     FacilityType
		wants bool
	}{
		{relay, short},
		{AdminCenter, c != w.capital()},
		{w.housingType(c), float64(c.Population()) > crowded*c.capacity(w)},
		{AutomatedMine, true},
		{Shipyard, true},
		{Defense, c.Count(Defense) < policingMax/policingPer},
	} {
		if x.wants && w.FacilityAvailable(x.t) && w.SuitsSite(c, x.t) == nil && w.BuildDays(c, x.t) <= maxAutoBuild {
			return x.t, true
		}
	}
	return 0, false
}

// housingType returns the cheapest habitat known that colony c can build.
func (w *World) housingType(c *Colony) FacilityType {
	for _, t := range []FacilityType{HollowAsteroid, InflatableHabitat} {
		if w.FacilityAvailable(t) && w.SuitsSite(c, t) == nil {
			return t
		}
	}
	return HabitatModule
}
