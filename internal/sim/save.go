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
// change to World: saves of other versions are refused, not converted.
const SaveVersion = 12

// VersionError reports a save of another version, which cannot be loaded.
type VersionError int

func (v VersionError) Error() string {
	return fmt.Sprintf("save is from another version of the game (format %d, this game reads %d)", int(v), SaveVersion)
}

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
				return h, VersionError(version)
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

// oldFactions brings a save from before there were more than three factions up
// to date: it gets the technologies known from the start and the factions
// whose conditions are met.
func (w *World) oldFactions() {
	w.grantStartingTechs()
	w.raiseKnown()
	for i := range w.Polities {
		p := &w.Polities[i]
		w.Risen[Xenophobes] = w.Risen[Xenophobes] || p.Level >= 4 && p.Contact != NoContact
		w.Risen[Luddites] = w.Risen[Luddites] || p.Level == MachineLevel
	}
	for i := range w.Colonies {
		c := &w.Colonies[i]
		w.Risen[Hedonists] = w.Risen[Hedonists] || c.Owner == 0 && c.Decadence == 1
		w.Risen[Luddites] = w.Risen[Luddites] || c.Uprising != nil
	}
}

// Load reads a world written by Save.
func Load(src io.Reader) (*World, error) {
	zr, err := gzip.NewReader(src)
	if err != nil {
		return nil, fmt.Errorf("load: not a save file: %w", err)
	}
	var head struct {
		Version int `json:"version"`
		World   struct {
			Central *Government
			Risen   *[]bool
			Trade   *ShipAutomation `json:"TradeAuto"`
			Ships   []struct{ Bombard bool }
		}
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
		return nil, VersionError(head.Version)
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
	w.arm()
	w.settleAll()
	if c := w.Capital(); head.World.Central == nil && c != nil { // a save from before it had a faction of its own
		w.Central = Government{Faction: c.Faction, NextCoup: c.NextCoup}
	}
	if head.World.Risen == nil {
		w.oldFactions()
	}
	if head.World.Trade == nil { // a save from before trade goods
		w.TradeAuto.Mode = Automatic
		if classes := StartingClasses(); w.ClassIndex(freighter) < 0 {
			w.Classes = append(w.Classes, classes[slices.IndexFunc(classes, func(c ShipClass) bool { return c.Name == freighter })])
		}
	}
	for i := range w.Polities { // saves from when those without a world left could declare war
		if p := &w.Polities[i]; p.War && p.Gone() {
			w.endWar(p)
		}
	}
	for i, old := range head.World.Ships { // saves from when ships bombarded everything or nothing
		if s := &w.Ships[i]; old.Bombard || s.Task.Kind == TaskBombard {
			s.Bombs = BombardAll
			if s.Task.Kind == TaskBombard {
				s.Task = Task{}
			}
		}
	}
	for i := range w.Colonies {
		for j := range w.Colonies[i].Training { // saves from before orders had a date
			if t := &w.Colonies[i].Training[j]; t.Ordered == 0 {
				t.Ordered = t.Ready - trainingTime(t.Army, t.Reserve)
			}
		}
	}
	return w, nil
}
