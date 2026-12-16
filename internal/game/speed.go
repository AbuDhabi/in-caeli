package game

// maxSpeed is the fastest game speed. Speed 0 is paused.
const maxSpeed = 4

// ticksForUpdate returns how many sim ticks to run in one Update call at the
// given speed. n counts Update calls; speed 1 runs a tick on every 15th one.
// See docs/architecture.md#speed-control.
func ticksForUpdate(speed int, n uint64) int {
	switch speed {
	case 1:
		if n%15 == 0 {
			return 1
		}
		return 0
	case 2:
		return 1
	case 3:
		return 6
	case 4:
		return 24
	}
	return 0
}
