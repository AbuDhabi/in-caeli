package sim

import (
	"compress/gzip"
	"encoding/json"
	"fmt"
	"io"
	"math/rand/v2"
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
	return w, nil
}
