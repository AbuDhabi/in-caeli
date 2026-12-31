package sim

import (
	"fmt"
	"strconv"
)

// Severity is how important an event is.
type Severity uint8

const (
	Info Severity = iota
	Notable
	Urgent
)

var severityNames = [...]string{"info", "notable", "urgent"}

func (s Severity) String() string { return severityNames[s] }

// EventKind is the type of an event. Auto-pause is set per kind.
type EventKind uint8

const (
	EventConstructionDone EventKind = iota
	EventLifeSupport                // a colony covers less than its need
	EventPopulationMilestone
	EventAutoBuild
	EventBreakthrough
	EventShipBuilt
	EventShipArrived
	EventOutOfSupplies
	EventSurveyDone
	EventColonyFounded
	EventLogistics
	EventOrderFailed
	EventUnrest
	EventRegimeChange // coups, new factions, worlds that left
	EventSecession    // demands and offers that wait for an answer
	EventGameLost
	EventSystemVisited
	EventLifeFound
	EventContact
	EventWar         // a war begins, or an enemy offers peace
	EventCombat      // an attack that is coming or going on
	EventDisaster    // accidents, natural disasters and what riots and uprisings left
	EventForgotten   // a technology was forgotten
	EventUprising    // machines rose
	EventContactLost // a colony is about to govern itself
	EventWarNews     // how battles and wars went

	NumEventKinds
)

// eventSeverity is the severity of each event kind. Urgent is what has begun or
// is about to happen and what the player can still act on; what is over and done
// is notable at most, however bad (human).
var eventSeverity = [NumEventKinds]Severity{
	EventConstructionDone:    Info,
	EventLifeSupport:         Urgent,
	EventPopulationMilestone: Notable,
	EventAutoBuild:           Info,
	EventBreakthrough:        Notable,
	EventShipBuilt:           Info,
	EventShipArrived:         Info,
	EventOutOfSupplies:       Urgent,
	EventSurveyDone:          Notable,
	EventColonyFounded:       Notable,
	EventLogistics:           Info,
	EventOrderFailed:         Notable,
	EventUnrest:              Urgent,
	EventRegimeChange:        Notable,
	EventSecession:           Urgent,
	EventGameLost:            Urgent,
	EventSystemVisited:       Notable,
	EventLifeFound:           Notable,
	EventContact:             Notable,
	EventWar:                 Urgent,
	EventCombat:              Urgent,
	EventDisaster:            Notable,
	EventForgotten:           Notable,
	EventUprising:            Urgent,
	EventContactLost:         Urgent,
	EventWarNews:             Notable,
}

// eventKeys are stable names of the event kinds, for the ui.autopause
// setting.
var eventKeys = [NumEventKinds]string{
	"construction_done", "life_support", "population_milestone", "auto_build",
	"breakthrough", "ship_built", "ship_arrived", "out_of_supplies", "survey_done",
	"colony_founded", "logistics", "order_failed", "unrest", "regime_change",
	"secession", "game_lost", "system_visited",
	"life_found", "contact", "war", "combat", "disaster", "forgotten",
	"uprising", "contact_lost", "war_news",
}

// Key returns the stable name of kind k.
func (k EventKind) Key() string { return eventKeys[k] }

// Severity returns the severity of events of kind k.
func (k EventKind) Severity() Severity { return eventSeverity[k] }

// Event is an entry in the event log.
type Event struct {
	Time   Time
	Kind   EventKind
	Colony ColonyID // -1 if none
	Auto   bool     // caused by automation
	Text   string
}

// Pauses reports whether events of kind k pause the game. By default
// urgent events pause and others do not; AutoPause overrides that per kind.
func (w *World) Pauses(k EventKind) bool {
	if v, ok := w.AutoPause[k]; ok {
		return v
	}
	return k.Severity() == Urgent
}

// event records an event. News of a colony out of contact waits until contact
// is back. The player does not hear of the daily life of other polities'
// colonies.
func (w *World) event(k EventKind, c ColonyID, auto bool, format string, args ...any) {
	e := Event{Time: w.Time, Kind: k, Colony: c, Auto: auto, Text: fmt.Sprintf(format, args...)}
	if c >= 0 && int(c) < len(w.Colonies) {
		col := &w.Colonies[c]
		if col.Owner != 0 && (k == EventConstructionDone || k == EventAutoBuild || k == EventLifeSupport || k == EventPopulationMilestone) {
			return
		}
		if col.Silent != nil {
			col.Silent.News = append(col.Silent.News, e)
			return
		}
	}
	w.log(e)
}

// log puts e in the event log and requests a pause if its kind pauses.
func (w *World) log(e Event) {
	w.Events = append(w.Events, e)
	if w.Pauses(e.Kind) {
		w.PauseRequested = true
	}
}

// shipEvent records news of ship s, which waits while s is out of contact.
func (w *World) shipEvent(s *Ship, k EventKind, c ColonyID, auto bool, format string, args ...any) {
	if s.Silent != nil {
		s.Silent.News = append(s.Silent.News, Event{Time: w.Time, Kind: k, Colony: c, Auto: auto, Text: fmt.Sprintf(format, args...)})
		return
	}
	w.event(k, c, auto, format, args...)
}

// formatPeople formats a number of people, such as "8.2 billion".
func formatPeople(n int64) string {
	f := float64(n)
	switch {
	case f >= 1e9:
		return strconv.FormatFloat(f/1e9, 'g', 3, 64) + " billion"
	case f >= 1e6:
		return strconv.FormatFloat(f/1e6, 'g', 3, 64) + " million"
	case f >= 1e3:
		return strconv.FormatFloat(f/1e3, 'g', 3, 64) + " thousand"
	}
	return strconv.FormatInt(n, 10)
}
