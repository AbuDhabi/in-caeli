package game

import (
	"fmt"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/AbuDhabi/in-caeli/internal/sim"
)

// bodyDetails returns the plain-text details of body id.
func bodyDetails(w *sim.World, id sim.BodyID) string {
	b := &w.Bodies[id]
	var sb strings.Builder
	line := func(format string, args ...any) { fmt.Fprintf(&sb, format+"\n", args...) }
	line("%s", b.Name)
	colonyLines(w, id, line)
	switch {
	case b.Star != nil:
		s := b.Star
		line("star, %s", s.Spectral(b.Temperature))
		line("Mass        %.3g M☉", b.Mass/sim.SolarMass)
		line("Radius      %.3g R☉", b.Radius/sim.SolarRadius)
		line("Luminosity  %.3g L☉", s.Luminosity/sim.SolarLuminosity)
		line("Temperature %.0f K", b.Temperature)
		line("Age         %.2f Gyr", s.Age/(1e9*sim.JulianYear))
		return sb.String()
	case b.Kind.IsBelt():
		line("%v", b.Kind)
		line("Orbit       %.3g to %.3g AU", (b.Orbit.A-b.BeltWidth/2)/sim.AU, (b.Orbit.A+b.BeltWidth/2)/sim.AU)
		richnessLines(w, id, line)
		return sb.String()
	case w.Bodies[b.Parent].Kind != sim.KindStar:
		line("%v moon of %s", b.Kind, w.Bodies[b.Parent].Name)
	default:
		line("%v planet", b.Kind)
	}
	line("Mass        %.3g M⊕", b.Mass/sim.EarthMass)
	line("Radius      %.0f km", b.Radius/1e3)
	line("Gravity     %.2f g", b.Gravity())
	o := b.Orbit
	if w.Bodies[b.Parent].Kind == sim.KindStar {
		line("Orbit       %.3f AU, e %.3f", o.A/sim.AU, o.E)
	} else {
		line("Orbit       %.0f km, e %.3f", o.A/1e3, o.E)
	}
	line("Period      %.1f days", o.Period()/86400)
	line("Temperature %.0f K", b.Temperature)
	if b.Atmosphere == sim.AtmNone {
		line("Atmosphere  none")
	} else {
		line("Atmosphere  %v, %.3g atm", b.Atmosphere, b.Pressure/sim.StandardAtmosphere)
		line("Air         %s", b.Composition)
		if b.Oxygen > 0 && b.Oxygen < 1 {
			line("Oxygen      %.1f%% of Earth's", 100*b.Oxygen)
		}
	}
	if b.Water > 0 && b.Hydrosphere != sim.HydroNone {
		line("Water       %v, %.0f%%", b.Hydrosphere, 100*b.Water)
	} else {
		line("Water       %v", b.Hydrosphere)
	}
	if b.TidallyLocked {
		line("Tidally locked")
	}
	field := "none"
	switch {
	case b.MagneticField:
		field = "natural"
	case b.Shielded():
		field = "projected"
	}
	line("Magnetic    %s", field)
	if sim.Terraformable(b) && !b.HoldsAir() {
		line("Too small or hot to hold air")
	}
	line("Habitability %d", b.Habitability)
	for _, pr := range w.HabitabilityProblems(b) {
		if pr.Gain > 0 {
			line("  %s (fixed: +%d)", pr.Text, pr.Gain)
		} else {
			line("  %s", pr.Text)
		}
	}
	if t := b.Terraform; t != nil {
		line("Terraformed %+.1f K since start, warming %+.1f K", b.Temperature-t.Temperature0, t.Warming)
	}
	for i := range w.Fleets {
		if f := &w.Fleets[i]; f.Body == id {
			line("Enemy       %s: %.0f hull, %.0f troops", f.Name, f.HP, f.Troops)
		} else if f.Target == id && w.Codebreaking() {
			line("Inbound     %s, arrives %v", f.Name, f.Arrive)
		}
	}
	lifeLines(w, id, line)
	richnessLines(w, id, line)
	return sb.String()
}

// colonyLines adds what is known of a colony on body id: the player's
// colonies with population and facilities, others with their owner.
func colonyLines(w *sim.World, id sim.BodyID, line func(string, ...any)) {
	c := w.ColonyAt(id)
	switch {
	case c == nil:
	case c.Owner == 0:
		line("Colony      yours, %v", c.Type)
		line("Population  %s", formatPeople(c.Population()))
		line("Facilities  %d", facilityCount(c))
		if c.Uprising != nil {
			line("Uprising    machines hold %.0f%%", 100*c.Uprising.Held)
		}
	default:
		line("Colony      of %s", w.Polities[c.Owner-1].Name)
		if c.Machines {
			line("Garrison    machines, as strong as %s soldiers", formatNumber(c.Garrison()))
		}
	}
}

// facilityCount returns the whole facilities of all types at colony c.
func facilityCount(c *sim.Colony) int {
	n := 0
	for _, f := range c.Facilities {
		n += f.Count
	}
	return n
}

// richnessLines adds the survey level and body id's richness.
func richnessLines(w *sim.World, id sim.BodyID, line func(string, ...any)) {
	line("Survey      %v", w.SurveyOf(id).Level)
	line("Richness    %s", richnessText(w, id))
}

// richnessText returns body id's richness, or before an orbital survey what
// is typical of its kind with a question mark.
func richnessText(w *sim.World, id sim.BodyID) string {
	b := &w.Bodies[id]
	if !w.Surveyed(id) {
		return fmt.Sprintf("%.2f?", b.Kind.TypicalRichness())
	}
	return fmt.Sprintf("%.2f", b.Richness)
}

// shipDetails returns the details panel text for ship s.
func shipDetails(w *sim.World, s *sim.Ship) string {
	var sb strings.Builder
	line := func(format string, args ...any) { fmt.Fprintf(&sb, format+"\n", args...) }
	line("%s", s.Name)
	line("%s", s.Class)
	if s.Manual {
		line("Manual, no automated jobs")
	}
	if age := w.ShipReportAge(s); age > 0 {
		line("Last known  %s ago (signal lag)", formatDuration(age))
	}
	switch {
	case s.Trip != nil && w.Time < s.Trip.Depart:
		line("Loading     until %v", s.Trip.Depart)
		line("Then to     %s", w.Bodies[s.Trip.Target].Name)
		line("Arrives     %v", s.Trip.Arrive)
	case s.Trip != nil:
		line("Flying to   %s", w.Bodies[s.Trip.Target].Name)
		line("Arrives     %v", s.Trip.Arrive)
		line("Speed       %.1f km/s top", s.Trip.Cruise/1e3)
	default:
		line("In orbit of %s", w.Bodies[s.Body].Name)
	}
	st := &s.Stats
	cargo := s.Load() * 1000
	line("Delta-v     %.1f km/s", w.DriveStats(st).DeltaV(s.Propellant, cargo)/1e3)
	line("Propellant  %.0f of %.0f t", s.Propellant/1000, st.Propellant/1000)
	switch {
	case st.Automated:
		line("Automated, no crew")
	case s.Crew > 0:
		line("Crew        %d", s.Crew)
	default:
		line("Crew        none (lost)")
	}
	if s.Eaters() > 0 {
		line("Supplies    %.0f days", s.SupplyDays())
	}
	switch {
	case st.Passengers > 0:
		line("Passengers  %d of %d", s.Colonists, st.PeopleCapacity())
	case s.Colonists > 0:
		line("Colonists   %d", s.Colonists)
	}
	if st.Cargo > 0 {
		line("Cargo       %.0f of %.0f t", s.Load(), st.Cargo/1000)
		for r, t := range s.Cargo {
			if t > 0 {
				line("  %v %.0f t", sim.Resource(r), t)
			}
		}
		for _, k := range s.Kits {
			line("  %s %g", sim.ItemName(k.Type, k.Product), float64(k.Parts)/100)
		}
	}
	if s.Asteroid != 0 {
		line("Pushes      a rock from the %v", s.Asteroid)
	}
	if st.Yards > 0 {
		line("Builds as   %g construction yards at a colony", st.Yards)
	}
	if st.Repair > 0 {
		line("Self-repair %.0f%% a day", 100*st.Repair)
	}
	if s.Task.Kind == sim.TaskClone {
		line("Copying     itself, %.0f%% done", 100*s.CloneProgress())
	}
	if st.Survey > 0 {
		line("Survey      %g points per day", w.SurveyRate(s))
	}
	if st.PowerUse > 0 {
		line("Power       %.0f%% of %.0f kW", 100*w.ShipPower(s), st.PowerUse/1e3)
	}
	if st.Relay {
		line("FTL relay on board")
	}
	if st.Sail {
		line("Laser sail on board")
	}
	if st.HP > 0 {
		line("Hull        %.0f of %.0f points", s.HP, st.HP)
	}
	if st.Attack > 0 {
		line("Firepower   %.0f", w.ShipFirepower(s))
	}
	if st.Jamming > 0 {
		line("Jamming     %.0f%% of enemy damage", 100*min(st.Jamming, 0.5))
	}
	if st.Troops > 0 {
		line("Troops      %.0f", s.Troops)
	}
	return sb.String()
}

// formatDuration formats a game duration such as "3 h 20 min" or "45 s".
func formatDuration(t sim.Time) string {
	switch {
	case t >= sim.Hour:
		return fmt.Sprintf("%d h %d min", t/sim.Hour, t%sim.Hour/sim.Minute)
	case t >= sim.Minute:
		return fmt.Sprintf("%d min", (t+sim.Minute-1)/sim.Minute)
	default:
		return fmt.Sprintf("%d s", t)
	}
}

// lifeLines adds what the player knows about life on body id.
func lifeLines(w *sim.World, id sim.BodyID, line func(string, ...any)) {
	line("Life        %s", w.LifeText(id))
	sv := w.SurveyOf(id)
	if l := w.Bodies[id].Life; l != nil && sv.Life >= sim.LifeConfirmed {
		for _, s := range wrap(l.Description, 34) {
			line("  %s", s)
		}
		if sv.Life == sim.LifeStudied {
			for _, s := range wrap("Study found "+w.StudyText(id)+".", 34) {
				line("  %s", s)
			}
		}
	}
	if sv.Policy != sim.BioNone {
		line("Policy      %v", sv.Policy)
	}
}

// wrap splits s into lines of at most n characters at spaces.
func wrap(s string, n int) []string {
	var out []string
	cur := ""
	for _, word := range strings.Fields(s) {
		if cur != "" && len(cur)+1+len(word) > n {
			out = append(out, cur)
			cur = ""
		}
		if cur != "" {
			cur += " "
		}
		cur += word
	}
	if cur != "" {
		out = append(out, cur)
	}
	return out
}

// wrapDetails splits details text into lines of at most cols runes,
// breaking at spaces, after a comma where it can. A continued
// "Label   value" line lines up under the value; any other continued line
// is indented two spaces past its start. A word longer than a line is
// left whole.
func wrapDetails(s string, cols int) []string {
	var out []string
	for _, l := range strings.Split(strings.TrimRight(s, "\n"), "\n") {
		if utf8.RuneCountInString(l) <= cols {
			out = append(out, l)
			continue
		}
		start := len(l) - len(strings.TrimLeft(l, " ")) // byte offset of the first word
		indent := start + 2
		if i := strings.Index(l, "  "); start == 0 && i > 0 {
			if j := strings.IndexFunc(l[i:], func(r rune) bool { return r != ' ' }); j > 0 {
				start = i + j
				indent = utf8.RuneCountInString(l[:start])
			}
		}
		if indent > cols/2 {
			indent = 2
		}
		prefix := l[:start]
		var words []string         // words on the line being filled
		width := func(k int) int { // of the line with the first k words
			n := utf8.RuneCountInString(prefix) + k - 1
			for _, w := range words[:k] {
				n += utf8.RuneCountInString(w)
			}
			return n
		}
		emit := func(k int) {
			out = append(out, prefix+strings.Join(words[:k], " "))
			words = slices.Clone(words[k:])
			prefix = strings.Repeat(" ", indent)
		}
		for _, w := range strings.Fields(l[start:]) {
			words = append(words, w)
			if len(words) == 1 || width(len(words)) <= cols {
				continue
			}
			// Break before w, or after the last comma if that line is
			// still at least half full.
			k := len(words) - 1
			for i := k; i > 0; i-- {
				if strings.HasSuffix(words[i-1], ",") {
					if width(i) >= cols/2 {
						k = i
					}
					break
				}
			}
			emit(k)
			if len(words) > 1 && width(len(words)) > cols {
				emit(len(words) - 1)
			}
		}
		emit(len(words))
	}
	return out
}
