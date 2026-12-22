package sim

import (
	"compress/gzip"
	"encoding/json"
	"fmt"
	"io"
	"math/rand/v2"
	"slices"
)

// SaveVersion is the save file format version. Bump it on any incompatible
// change to World.
const SaveVersion = 1

// saveFile is the top level of a save file.
type saveFile struct {
	Version int    `json:"version"`
	RNG     []byte `json:"rng"` // PCG state; encoding/json cannot save *rand.Rand
	World   *World `json:"world"`
}

// Save writes w as gzip-compressed JSON.
func (w *World) Save(dst io.Writer) error {
	w.rand()
	state, err := w.rngSrc.MarshalBinary()
	if err != nil {
		return fmt.Errorf("save rng: %w", err)
	}
	zw := gzip.NewWriter(dst)
	if err := json.NewEncoder(zw).Encode(saveFile{Version: SaveVersion, RNG: state, World: w}); err != nil {
		return fmt.Errorf("save world: %w", err)
	}
	return zw.Close()
}

// SaveHeader summarizes a save for the load list.
type SaveHeader struct {
	Empire string
	Time   Time
}

// ReadSaveHeader reads a save's empire and date without loading the world.
// Save writes the version before the world, and Empire and Time near the
// start of the world, so only the first few kilobytes are decompressed.
func ReadSaveHeader(src io.Reader) (SaveHeader, error) {
	var h SaveHeader
	zr, err := gzip.NewReader(src)
	if err != nil {
		return h, fmt.Errorf("load: not a save file: %w", err)
	}
	dec := json.NewDecoder(zr)
	key := func() (string, error) {
		t, err := dec.Token()
		if err != nil {
			return "", fmt.Errorf("load: %w", err)
		}
		k, _ := t.(string)
		return k, nil
	}
	open := func() error {
		if t, err := dec.Token(); err != nil || t != json.Delim('{') {
			return fmt.Errorf("load: not a save file")
		}
		return nil
	}
	if err := open(); err != nil {
		return h, err
	}
	version := 0
	for dec.More() {
		k, err := key()
		if err != nil {
			return h, err
		}
		switch k {
		case "version":
			if err := dec.Decode(&version); err != nil {
				return h, fmt.Errorf("load: %w", err)
			}
		case "world":
			if version != SaveVersion {
				return h, fmt.Errorf("load: save version %d, this game reads version %d", version, SaveVersion)
			}
			if err := open(); err != nil {
				return h, err
			}
			for seen := 0; seen < 2 && dec.More(); {
				k, err := key()
				if err != nil {
					return h, err
				}
				var v any = &json.RawMessage{}
				switch k {
				case "Empire":
					v, seen = &h.Empire, seen+1
				case "Time":
					v, seen = &h.Time, seen+1
				}
				if err := dec.Decode(v); err != nil {
					return h, fmt.Errorf("load: %w", err)
				}
			}
			return h, nil
		default:
			var skip json.RawMessage
			if err := dec.Decode(&skip); err != nil {
				return h, fmt.Errorf("load: %w", err)
			}
		}
	}
	return h, fmt.Errorf("load: save has no world")
}

// Load reads a world written by Save.
func Load(src io.Reader) (*World, error) {
	zr, err := gzip.NewReader(src)
	if err != nil {
		return nil, fmt.Errorf("load: not a save file: %w", err)
	}
	var head struct {
		Version int `json:"version"`
	}
	var f saveFile
	data, err := io.ReadAll(zr)
	if err != nil {
		return nil, fmt.Errorf("load: %w", err)
	}
	if err := json.Unmarshal(data, &head); err != nil {
		return nil, fmt.Errorf("load: %w", err)
	}
	if head.Version != SaveVersion {
		return nil, fmt.Errorf("load: save version %d, this game reads version %d", head.Version, SaveVersion)
	}
	if err := json.Unmarshal(data, &f); err != nil {
		return nil, fmt.Errorf("load: %w", err)
	}
	if f.World == nil {
		return nil, fmt.Errorf("load: save has no world")
	}
	w := f.World
	w.rngSrc = &rand.PCG{}
	if err := w.rngSrc.UnmarshalBinary(f.RNG); err != nil {
		return nil, fmt.Errorf("load rng: %w", err)
	}
	w.rng = rand.New(w.rngSrc)
	w.migrate()
	return w, nil
}

// migrate updates a world from an older save: it adds the starting classes
// the save lacks, gives ships built before conflict (M10) their hit
// points, and turns old cabal influence into faction loyalty (M11).
func (w *World) migrate() {
	// Saves before magnetic fields: derive them, as generation does.
	for i := range w.Bodies {
		b := &w.Bodies[i]
		moon := b.Parent != NoBody && int(b.Parent) < len(w.Bodies) && w.Bodies[b.Parent].Kind != KindStar
		b.MagneticField = NaturalField(b.Kind, b.Mass, moon, b.TidallyLocked)
		// Habitability now counts radiation on unshielded worlds.
		if b.Kind != KindStar && b.Kind != KindAsteroidBelt && b.Kind != KindCometBelt && b.Radius > 0 {
			ocean := 0.0
			if b.Hydrosphere == HydroOceans {
				ocean = b.OceanCover
			}
			b.Habitability = Habitability(b.Kind, b.Gravity(), b.Temperature, b.atm(), b.Hydrosphere, ocean, b.Composition, b.Shielded())
		}
	}
	// Saves before weighted terraforming had one option per colony, in an
	// older numbering with separate thicken and thin options.
	for i := range w.Colonies {
		c := &w.Colonies[i]
		if c.OldTerraform == 0 {
			continue
		}
		old := []TerraformOption{0, TerraformGreenhouse, TerraformMirrors, TerraformShades, TerraformAtmosphere, TerraformAtmosphere, TerraformOxygenate, TerraformWater}
		if int(c.OldTerraform) < len(old) {
			c.Terraform[old[c.OldTerraform]] = 1
		}
		if c.OldTerraform == 4 {
			c.AtmTarget = 3 // old thickening went up to 3 atm
		}
		c.OldTerraform = 0
	}
	// Colonies carry their body's name since colony renaming was dropped.
	for i := range w.Colonies {
		if c := &w.Colonies[i]; int(c.Body) < len(w.Bodies) {
			c.Name = w.Bodies[c.Body].Name
		}
	}
	// Saves before M12 did not record the order technologies were learned.
	if r := &w.Research; len(r.Learned) == 0 {
		for id, k := range r.Known {
			if k {
				r.Learned = append(r.Learned, TechID(id))
			}
		}
	}
	// Technologies that have become core since the save cannot stay missed.
	for id := range Techs {
		if Techs[id].Core {
			w.Research.Missed[id] = false
		}
	}
	w.Research.sumModifiers() // technology effects change between versions
	if !w.YardDays {
		w.convertBuildProgress()
	}
	if !w.PowerTypes {
		w.migratePower()
	}
	if !w.CompactKits {
		w.migrateCompactKits()
	}
	if !w.ModuleFounding {
		w.migrateModuleFounding()
	}
	if !w.RelayNeed {
		w.migrateRelayNeed()
	}
	for _, cl := range StartingClasses() {
		if !slices.ContainsFunc(w.Classes, func(c ShipClass) bool { return c.Name == cl.Name }) {
			w.Classes = append(w.Classes, cl)
		}
	}
	// Politics before M11 had cabal influence instead of loyalty.
	if p := &w.Politics; p.Active() && len(p.Candidates) == 0 {
		for k := range p.Factions {
			p.Factions[k].Loyalty = p.Factions[k].Satisfaction
		}
		w.fillCandidates()
		w.updateSupport()
	}
	for i := range w.Ships {
		s := &w.Ships[i]
		if s.Stats.HP > 0 {
			continue
		}
		for _, cl := range w.Classes {
			if cl.Name == s.Class {
				st := cl.Stats()
				s.Stats.HP, s.Stats.Attack, s.Stats.Troops = st.HP, st.Attack, st.Troops
			}
		}
		s.HP = s.Stats.HP
	}
}

// convertBuildProgress turns the queue progress of a save from before
// realistic build times, in work points, into yard-days, keeping each
// project's share done.
func (w *World) convertBuildProgress() {
	oldWork := map[FacilityType]float64{Farm: 2000, NuclearPlant: 4000, Mine: 3000, Refinery: 4000, Factory: 5000,
		ConstructionYard: 4000, ResearchLab: 5000, School: 2000, HabitatModule: 6000, Shipyard: 8000, Spaceport: 6000,
		Defense: 6000, AdminCenter: 6000, RelayStation: 500, Terraformer: 6000}
	const oldShipWorkPerTonne = 20
	for i := range w.Colonies {
		c := &w.Colonies[i]
		for j := range c.Queue {
			it := &c.Queue[j]
			if old := oldWork[it.Type]; old > 0 {
				it.Progress = min(it.Progress/old, 1) * Facilities[it.Type].Work
			}
		}
		for j := range c.ShipQueue {
			o := &c.ShipQueue[j]
			if o.Class < len(w.Classes) {
				o.Progress *= ShipDaysPerTonne / oldShipWorkPerTonne
			}
		}
	}
	w.YardDays = true
}
