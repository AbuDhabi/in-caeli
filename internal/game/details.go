package game

import (
	"fmt"
	"strings"

	"github.com/AbuDhabi/in-caeli/internal/sim"
)

// bodyDetails returns the plain-text details of body id.
func bodyDetails(w *sim.World, id sim.BodyID) string {
	b := &w.Bodies[id]
	var sb strings.Builder
	line := func(format string, args ...any) { fmt.Fprintf(&sb, format+"\n", args...) }
	line("%s", b.Name)
	switch {
	case b.Star != nil:
		s := b.Star
		line("star, %s", s.Spectral(b.Temperature))
		line("Mass        %.3g solar masses", b.Mass/sim.SolarMass)
		line("Radius      %.3g solar radii", b.Radius/sim.SolarRadius)
		line("Luminosity  %.3g solar luminosities", s.Luminosity/sim.SolarLuminosity)
		line("Temperature %.0f K", b.Temperature)
		line("Age         %.2f Gyr", s.Age/(1e9*sim.JulianYear))
		return sb.String()
	case b.Kind.IsBelt():
		line("%v", b.Kind)
		line("Orbit       %.3g to %.3g AU", (b.Orbit.A-b.BeltWidth/2)/sim.AU, (b.Orbit.A+b.BeltWidth/2)/sim.AU)
		return sb.String()
	case b.Parent != 0:
		line("%v moon of %s", b.Kind, w.Bodies[b.Parent].Name)
	default:
		line("%v planet", b.Kind)
	}
	line("Mass        %.3g Earth masses", b.Mass/sim.EarthMass)
	line("Radius      %.0f km", b.Radius/1e3)
	o := b.Orbit
	if b.Parent == 0 {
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
	}
	switch b.Hydrosphere {
	case sim.HydroOceans:
		line("Water       oceans, %.0f%%", 100*b.OceanCover)
	default:
		line("Water       %v", b.Hydrosphere)
	}
	if b.TidallyLocked {
		line("Tidally locked")
	}
	line("Habitability %d", b.Habitability)
	return sb.String()
}
