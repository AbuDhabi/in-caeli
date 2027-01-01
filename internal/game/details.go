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
	case b.Kind == sim.KindRocky:
		line("rocky planet")
	default: // the other kinds are nouns already
		line("%v", b.Kind)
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
		if b.Greenhouse != 0 {
			line("Greenhouse  ×%.2f of natural air", 1+b.Greenhouse)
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
	if b.Kind.IsSolid() && !b.HoldsAir() {
		line("Too small or hot to hold air")
	}
	switch {
	case b.Habitability > 0:
		line("Habitability %d", b.Habitability)
	case w.Improvable(id):
		line("Habitability 0, can be improved")
	default:
		line("Habitability 0, cannot be improved")
	}
	if b.Kind.IsSolid() {
		for _, p := range w.Subjects() {
			line("  %d for the %s", w.HabitabilityFor(p.ID, b), p.Species.Name)
		}
	}
	for _, pr := range w.HabitabilityProblems(b) {
		if pr.Gain > 0 {
			line("  %s (fixed: +%d)", pr.Text, pr.Gain)
		} else {
			line("  %s", pr.Text)
		}
	}
	if t := b.Terraform; t != nil {
		line("Terraformed %+.1f K since start", b.Temperature-t.Temperature0)
	}
	for i := range w.Fleets {
		if f := &w.Fleets[i]; f.Body == id && w.Polities[f.Polity-1].Contact != sim.NoContact {
			who := "Fleet"
			if w.Polities[f.Polity-1].War {
				who = "Enemy"
			}
			line("%-11s %s: %s, %.0f hull", who, f.Name, plural(f.Ships(), "warship"), f.HP)
			if f.Army+f.Marines > 0 {
				line("  %s", forcesText(f.Army, f.Marines, 0, 0))
			}
		} else if f.Target == id && w.Codebreaking() {
			line("Inbound     %s, arrives %v", f.Name, f.Arrive)
		}
	}
	if b := w.BattleAt(id); b != nil {
		line("Battle      at %s km", formatNumber(b.Distance/1000))
	}
	lifeLines(w, id, line)
	richnessLines(w, id, line)
	return sb.String()
}

// colonyLines adds what is known of the colonies at body id: the player's with
// population and facilities, others with their owner.
func colonyLines(w *sim.World, id sim.BodyID, line func(string, ...any)) {
	for _, c := range w.OwnColonies(id) {
		c, age := w.KnownColony(c)
		if c.Species != 0 {
			line("Colony      yours, of the %s", w.Polities[c.Species-1].Species.Name)
		} else if c.Type == sim.Surface {
			line("Colony      yours, on the surface")
		} else {
			line("%s", c.Name)
			line("Habitat     yours, %v", c.Type)
			if s := w.HabitatTug(c); w.UnderWay(c) {
				line("In tow      by %s to %s", s.Name, w.Bodies[s.Trip.Target].Name)
			}
		}
		if age > 0 {
			line("No contact  as of %s ago", formatAge(age))
		}
		line("Population  %s", formatPeople(c.Population()))
		line("Facilities  %d", c.FacilityCount())
		if c.Damage > 0 {
			line("Destroyed   %.0f%% of its living space", 100*c.Damage)
		}
		if text := forcesText(c.Army, c.Marines, c.RobotArmy, c.RobotMarines); text != "" {
			line("Garrison    %s", text)
		}
		if c.Uprising != nil {
			line("Uprising    machines hold %.0f%%", 100*c.Uprising.Held)
		}
		if c.CivilWar != nil {
			line("Civil war   rebels hold %.0f%%", 100*c.CivilWar.Held)
		}
		if foes := w.Foes(c); len(foes) > 0 {
			line("Ground war  with %s", foes[0].Name)
		}
	}
	for c := range w.ColoniesAt(id) {
		if c.Ours() || w.Polities[c.Owner-1].Contact == sim.NoContact {
			continue
		}
		if c.Type != sim.Surface {
			line("%s", c.Name)
		}
		p := &w.Polities[c.Owner-1]
		line("Colony      of %s", p.Name)
		if p.Level >= 4 && p.Info < sim.InfoPeople {
			continue // we know nothing more
		}
		line("Population  %s", formatPeople(c.Population()))
		if full, left := w.LaserHP(c); full > 0 {
			line("Laser       %.0f of %.0f hit points", left, full)
		}
		if c.Damage > 0 {
			line("Destroyed   %.0f%% of its living space", 100*c.Damage)
		}
		if c.Machines > 0 {
			line("Garrison    machines, as strong as %s militia", formatNumber(w.Garrison(c)))
		} else {
			line("Garrison    as strong as %s militia", formatNumber(w.Garrison(c)))
		}
	}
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
	s, age := w.KnownShip(s)
	var sb strings.Builder
	line := func(format string, args ...any) { fmt.Fprintf(&sb, format+"\n", args...) }
	line("%s", s.Name)
	line("%s", s.Class)
	if s.Manual {
		line("Manual, no automated jobs")
	}
	if age > 0 {
		line("No contact  as of %s ago", formatAge(age))
	} else {
		line("In contact")
	}
	switch {
	case s.Trip != nil && s.Trip.Drift:
		line("Drifting    out of %s", w.Systems[w.SystemOf(s.Trip.Target)].Name)
		line("Lost        %v", s.Trip.Arrive)
		line("Speed       %.1f km/s top", s.Trip.Cruise/1e3)
	case s.Trip != nil:
		line("Flying to   %s", w.Bodies[s.Trip.Target].Name)
		line("Arrives     %v", s.Trip.Arrive)
		line("Speed       %.1f km/s top", s.Trip.Cruise/1e3)
	default:
		line("In orbit of %s", w.Bodies[s.Body].Name)
	}
	st := &s.Stats
	line("Delta-v     %.1f km/s", w.DriveStats(st).DeltaV(s.Propellant, 1000*s.Cargo)/1e3)
	line("Propellant  %.0f of %.0f t", s.Propellant/1000, st.Propellant/1000)
	if st.WarpFuel > 0 {
		line("Helium-3    %.0f of %.0f t", s.WarpFuel, st.WarpFuel)
	}
	if s.AutomationLost > 0 {
		left, _ := s.Automation()
		line("Automation  %d of %d modules left", left, left+s.AutomationLost)
	}
	of := func(id sim.PolityID) string { // whose people they are, if not human
		if id == 0 {
			return ""
		}
		return ", " + w.SpeciesName(id)
	}
	settlers := ""
	if s.Colonists > 0 {
		settlers = of(s.Settlers)
	}
	switch {
	case st.Automated:
		line("Crew        0, automated")
	case s.Crew >= st.Crew:
		line("Crew        %d%s", s.Crew, of(s.Species))
	default:
		line("Crew        %d of %d%s", s.Crew, st.Crew, of(s.Species))
	}
	if staff := s.Staff(); staff < 1 {
		line("Works at    %.0f%% of full strength", 100*staff)
	}
	switch {
	case st.Passengers > 0:
		line("Passengers  %d of %d%s", s.Colonists, st.PeopleCapacity(), settlers)
	case st.Colonists > 0:
		line("Colonists   %d of %d%s", s.Colonists, st.Colonists, settlers)
	}
	if st.Troops > 0 {
		line("Soldiers    %s of %s", formatNumber(s.Soldiers()), formatNumber(st.Troops))
	} else if n := s.PrizeCrew(); n > 0 {
		line("Prize crew  %s marines", formatNumber(n))
	}
	if s.Soldiers() > 0 {
		line("  %s", forcesText(s.Army, s.Marines, s.RobotArmy, s.RobotMarines))
	}
	awake := s.AwakeAboard()
	switch {
	case s.Eaters() > 0:
		line("Supplies    %.0f days for %d awake", s.SupplyDays(), awake)
		if st.Recycles > 0 {
			line("  Recycling feeds %d of them", st.Recycles)
		}
	case awake > 0:
		line("Supplies    unused, recycling feeds all %d awake", awake)
	case st.Supplies > 0:
		line("Supplies    %.0f%% full, nobody aboard is awake", 100*s.Supplies/st.Supplies)
	}
	if n := s.People() - awake; n > 0 {
		line("  %d in cryo use none", n)
	}
	if st.Cargo > 0 {
		line("Cargo       %s of %s t", formatNumber(s.Cargo), formatNumber(st.Cargo))
		if s.Cargo > 0 {
			line("  goods from %s", w.Bodies[s.CargoFrom].Name)
		}
	}
	if s.Asteroid != 0 {
		line("Pushes      a rock from the %v", s.Asteroid)
	}
	if st.Build > 0 {
		line("Builds      %s points a day, %d in queue", formatPoints(w.ShipBuildPoints(s)), len(s.Queue))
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
	if use, _, _ := w.Power(st); use > 0 {
		line("Power       %.0f%% of %.0f kW", 100*w.ShipPower(s), use/1e3)
	}
	if st.Relay {
		line("Relay on board")
	}
	if st.Refuels {
		line("Refuels other ships")
	}
	if st.Sail {
		line("Laser sail on board")
	}
	if st.HP > 0 {
		line("Hull        %.0f of %.0f points", s.HP, st.HP)
	}
	if st.Attack > 0 {
		line("Firepower   %.0f, up to %s km", w.ShipFirepower(s), formatNumber(st.Reach()/1000))
		if left, full := s.Missiles(); full > 0 {
			line("Missiles    %d of %d", left, full)
		}
	}
	if st.Intercept > 0 {
		line("Interception %g missile damage an hour", st.Intercept)
	}
	if st.Jamming > 0 {
		line("Jamming     %.0f%% of enemy fire", 100*min(st.Jamming, 0.5))
	}
	return sb.String()
}

// forcesText lists soldiers as armies and marine battalions of people and robots.
func forcesText(army, marines, robotArmy, robotMarines float64) string {
	var parts []string
	if army > 0 {
		parts = append(parts, formatForce(army, true))
	}
	if marines > 0 {
		parts = append(parts, formatForce(marines, false)+" of marines")
	}
	if robotArmy > 0 {
		parts = append(parts, formatRobots(robotArmy, true))
	}
	if robotMarines > 0 {
		parts = append(parts, formatRobots(robotMarines, false))
	}
	return strings.Join(parts, ", ")
}

// formatAge formats how old the last report of a ship or colony is.
func formatAge(t sim.Time) string {
	if t < 2*sim.Day {
		return fmt.Sprintf("%d hours", t/sim.Hour)
	}
	return formatBuildTime(float64(t) / float64(sim.Day))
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
