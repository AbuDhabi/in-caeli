package sim

import (
	"fmt"
	"math"
)

// Jobs: every worker of a colony does one of five. See
// docs/design/economy.md#workers.

// Job is what a colony's workers do.
type Job uint8

const (
	JobLifeSupport Job = iota
	JobIndulgences
	JobIndustry
	JobResearch
	JobPatronage // raises loyalty and does nothing else (human)

	NumJobs
)

var jobNames = [NumJobs]string{"life support", "indulgences", "industry", "research", "patronage"}

func (j Job) String() string { return jobNames[j] }

// freeJobs are those that cover no need.
var freeJobs = [...]Job{JobIndustry, JobResearch, JobPatronage}

// freeShare returns the share of targets t that goes to freeJobs.
func freeShare(t [NumJobs]float64) float64 {
	sum := 0.0
	for _, j := range freeJobs {
		sum += t[j]
	}
	return sum
}

const (
	WorkforceShare = 0.4 // share of the people who work before policies and technology

	harshRelief   = 0.3  // life support need that richness 1 saves on a hostile world, share of workers
	mildNeed      = 0.05 // life support need at habitability 100
	indulgeNeed   = 0.04 // indulgences needed at richness 1 without decadence
	indulgeDecay  = 0.4  // added to that at full decadence
	crowd         = 1000 // workers that make one point; more make its square root
	researchRate  = 2    // research points against industry points of as many workers
	automatedGain = 0.25 // output added by an automated mine, factory or lab

	habitatRichness  = 0.5  // share of its body's richness a habitat gets
	elevatorRichness = 0.75 // the same at a world with a space elevator

	targetMargin = 1.02 // life support the automatic target gives, against the need

	laborSlow = 0.001 // share of the workers who change jobs in a month at stability 0
	laborFast = 0.015 // the same at stability 100, or to cover a need

	surplusBirths  = 0.5 // share of the life support surplus added to births
	surplusMax     = 0.1 // most births it adds
	fullIndulgence = 0.5 // surplus of indulgences that has its full effect

	drillingGain    = 0.1  // deep crust drilling on rocky worlds
	airlessGain     = 0.2  // lunar mass drivers under airlessAtm
	airlessAtm      = 0.1  // atm
	furnaceGain     = 0.2  // solar furnaces from furnaceLight
	furnaceLight    = 0.5  // starlight, Earth's is 1
	icyGain         = 0.5  // plasma ore separation at icy bodies
	ringGain        = 0.25 // orbital rings from ringPeople
	ringPeople      = 1e9
	exploitGain     = 0.05 // life support output from an exploited biosphere, per level
	symbiontLife    = 1.25 // life support output multiplier of alien symbionts
	planIndulgences = 0.8  // indulgence output multiplier under five-year plans
	warIndulgences  = 0.5  // the same under total mobilization
	volcanoNeed     = 0.1  // share of the workers a volcanic winter adds to the life support need
	flareOutput     = 0.5  // industry and research after a stellar flare
)

// unrestLife is the share of its life support a colony keeps up in each
// stage of unrest.
var unrestLife = [NumUnrestStages]float64{1, 0.97, 0.95, 0.9, 0.85}

// Workers returns how many of colony c's people work.
func (w *World) Workers(c *Colony) float64 { return float64(c.Population()) * w.workShare(c) }

// Richness returns the richness colony c works with: a habitat gets half of
// its body's (decision, human).
func (w *World) Richness(c *Colony) float64 {
	r := w.Bodies[c.Body].Richness
	switch {
	case c.Type == Surface:
		return r
	case w.Bodies[c.Body].Kind.IsSolid() && w.Research.Known[TechSpaceElevator]:
		return r * elevatorRichness
	}
	return r * habitatRichness
}

// Habitability returns how well life support works at colony c, 0 to 100.
func (w *World) Habitability(c *Colony) int { return int(math.Round(100 * w.habitability(c))) }

// habitability returns the habitability people at colony c live in, 0 to 1.
func (w *World) habitability(c *Colony) float64 {
	if c.Type != Surface {
		return 0
	}
	if c.Species != 0 {
		return float64(w.HabitabilityFor(c.Species, &w.Bodies[c.Body])) / 100
	}
	return float64(w.Bodies[c.Body].Habitability) / 100
}

// Adrift reports whether colony c is a habitat away from any world: in open
// space or in tow. It keeps itself alive, but everybody works in life support
// (human).
func (w *World) Adrift(c *Colony) bool {
	return c.Type != Surface && w.Bodies[c.Body].Kind == KindStar
}

// allLife is the allocation of a habitat adrift.
var allLife = [NumJobs]float64{JobLifeSupport: 1}

// need returns the share of the workers that job j, life support or
// indulgences, takes at output 1.
func (w *World) need(c *Colony, j Job) float64 {
	r := w.Richness(c)
	if j == JobIndulgences {
		return (indulgeNeed + indulgeDecay*c.Decadence) * w.Modifier(ModIndulgenceNeed) / r // infinite at richness 0
	}
	h := w.habitability(c)
	n := (1-h)*(1-harshRelief*r) + h*mildNeed
	if w.Time < c.VolcanoUntil && h > 0 && !w.Research.Known[TechPrecisionFermentation] {
		n += volcanoNeed
	}
	return n
}

// output returns what multiplies the work of colony c in job j, apart from
// what applies to research in the whole empire (ResearchModifier).
func (w *World) output(c *Colony, j Job) float64 {
	if c.Outpost && w.NeedsSpace(c) {
		return 0 // a stranded crew has no means to live (human)
	}
	u := c.Uprising
	if u != nil && u.Shutdown && u.Job() == j {
		return 0
	}
	f := unrestOutput[c.Unrest]
	if j == JobLifeSupport {
		f = unrestLife[c.Unrest]
	}
	if u != nil {
		f *= 1 - u.Held // what the machines hold makes nothing
	}
	f *= 1 + w.GoodsBoost(c)
	if j == JobPatronage { // wealth to give away: neither infrastructure nor technology adds to it
		return f * w.Richness(c)
	}
	if j == JobIndustry || j == JobResearch {
		f *= 1 - c.rebels() // in a civil war each side feeds its own people
	}
	f *= w.InfrastructureGain(c)
	b := &w.Bodies[c.Body]
	if j != JobLifeSupport && c.Type == Surface && (b.Kind == KindRocky || b.Kind == KindSuperEarth) && w.Research.Known[TechDeepDrilling] {
		f *= 1 + drillingGain
	}
	switch j {
	case JobLifeSupport:
		f *= w.Modifier(ModLifeSupport) * w.exploitFactor(c)
		if w.symbiotic(c) {
			f *= symbiontLife
		}
	case JobIndulgences:
		f *= w.Modifier(ModIndulgences)
		if w.policyOn(PolicyFiveYearPlans) {
			f *= planIndulgences
		}
		if w.policyOn(PolicyMobilization) {
			f *= warIndulgences
		}
	case JobIndustry:
		f *= w.Richness(c) * w.Modifier(ModIndustry) * w.charterFactor(c) * (1 + socialIndustry*w.trait(c, Sociality))
		f *= w.automatedFactor(c, AutomatedMine) * w.automatedFactor(c, AutomatedFactory)
		if (b.Kind == KindIcyWorld || b.Kind == KindCometBelt) && w.Research.Known[TechPlasmaOreSeparation] {
			f *= 1 + icyGain
		}
		if c.Type == Surface && c.Population() >= ringPeople && w.Research.Known[TechOrbitalRings] {
			f *= 1 + ringGain
		}
		if c.Type == Surface && b.atm() < airlessAtm && w.Research.Known[TechMassDrivers] {
			f *= 1 + airlessGain
		}
		if w.Research.Known[TechSolarFurnaces] && w.Starlight(c.Body) >= furnaceLight {
			f *= 1 + furnaceGain
		}
	case JobResearch:
		f *= w.Richness(c) * (1 + horizonResearch*w.trait(c, Horizon))
		f *= w.automatedFactor(c, AutomatedLab)
	}
	if (j == JobIndustry || j == JobResearch) && w.Time < c.FlareUntil {
		f *= flareOutput
	}
	return f
}

// automatedFactor returns what an automated facility of type t multiplies
// the output of colony c's job by. Safety regulation keeps only part of the
// gain of those that can rise up.
func (w *World) automatedFactor(c *Colony, t FacilityType) float64 {
	switch {
	case !c.Has(t):
		return 1
	case t != AutomatedMine && w.policyOn(PolicySafety):
		return 1 + safetyBonus*automatedGain
	}
	return 1 + automatedGain
}

// JobNeed returns the share of colony c's workers that covers its need for
// job j, life support or indulgences; infinite where no number does.
func (w *World) JobNeed(c *Colony, j Job) float64 {
	f := w.output(c, j)
	if f <= 0 {
		return math.Inf(1)
	}
	n := w.need(c, j) / f
	if j == JobLifeSupport && w.Adrift(c) {
		return min(1, n)
	}
	return n
}

// lifeNeed returns JobNeed for life support without foreign goods. Allocation
// plans with it: when goods run out, workers are too slow to take their place.
func (w *World) lifeNeed(c *Colony) float64 {
	return w.JobNeed(c, JobLifeSupport) * (1 + w.GoodsBoost(c))
}

// Met returns how much of the need for job j, life support or indulgences,
// colony c covers: 1 is all of it, more is a surplus.
func (w *World) Met(c *Colony, j Job) float64 { return c.Share[j] / w.JobNeed(c, j) }

// points returns the industry points a day of colony c's workers in job j:
// the square root of their number (decision, human).
func (w *World) points(c *Colony, j Job) float64 {
	return math.Sqrt(w.Workers(c)*c.Share[j]/crowd) * w.output(c, j)
}

// IndustryPoints returns the industry points colony c makes a day.
func (w *World) IndustryPoints(c *Colony) float64 { return w.points(c, JobIndustry) }

// ResearchPoints returns the research points colony c makes a day.
func (w *World) ResearchPoints(c *Colony) float64 { return w.baseResearch(c) * w.ResearchModifier() }

// baseResearch is ResearchPoints before the empire's modifiers.
func (w *World) baseResearch(c *Colony) float64 {
	return researchRate*w.points(c, JobResearch) + w.studyPoints(c)
}

// AutoTarget returns how allocation automation shares out colony c's
// workers: its needs first, life support (with that of a magnetic field)
// before indulgences, then a share for terraforming, then the patronage that is
// expected or that keeps the world from resentment, and the rest by the weights of industry and
// research, all within the limits of the faction in power.
func (w *World) AutoTarget(c *Colony) (t [NumJobs]float64) {
	if w.Adrift(c) {
		return allLife
	}
	t[JobLifeSupport] = w.lifeShare(c)
	left := 1 - t[JobLifeSupport]
	if n := w.JobNeed(c, JobIndulgences); !math.IsInf(n, 1) {
		_, hi := w.JobLimits(c, t, JobIndulgences)
		t[JobIndulgences] = min(left, n, hi)
	}
	left -= t[JobIndulgences]
	if w.Terraforming(c) {
		t[JobLifeSupport] += terraformShare * left
		left -= terraformShare * left
	}
	t[JobPatronage] = min(patronageAuto*left, w.patronageNeed(c))
	left -= t[JobPatronage]
	a := 0.5
	if sum := c.IndustryWeight + c.ResearchWeight; sum > 0 {
		a = c.IndustryWeight / sum
	}
	t[JobIndustry], t[JobResearch] = left*a, left*(1-a)
	return w.limited(c, t)
}

// living returns the living conditions of colony c, 0 to 1: the mean of
// the needs met, each at most in full.
func (w *World) living(c *Colony) float64 {
	return (min(1, w.Met(c, JobLifeSupport)) + min(1, w.Met(c, JobIndulgences))) / 2
}

// startJobs puts a new colony's workers where automation wants them.
func (w *World) startJobs(c *Colony) {
	c.Allocation, c.IndustryWeight, c.ResearchWeight = Automatic, 1, 1
	c.Target = w.AutoTarget(c)
	c.Share = c.Target
}

// LaborSpeed returns the share of colony c's workers that can change jobs in
// a month to follow the targets.
func (w *World) LaborSpeed(c *Colony) float64 { return w.laborSpeed(c, c.Stability) }

func (w *World) laborSpeed(c *Colony, stability float64) float64 {
	return (laborSlow + (laborFast-laborSlow)*stability/100) * laborFactor[c.Faction] * w.Modifier(ModLabor)
}

// needs returns the shares of colony c's workers that its people want
// themselves: life support, with that of a magnetic field, and indulgences as
// far as they need them, and the rest as the targets split it.
func (w *World) needs(c *Colony) (n [NumJobs]float64) {
	n[JobLifeSupport] = min(1, w.lifeNeed(c)+w.fieldNeed(c))
	if i := w.JobNeed(c, JobIndulgences); !math.IsInf(i, 1) {
		n[JobIndulgences] = min(1-n[JobLifeSupport], i)
	}
	left := 1 - n[JobLifeSupport] - n[JobIndulgences]
	n[JobIndustry] = left
	if free := freeShare(c.Target); free > 0 {
		for _, j := range freeJobs {
			n[j] = left * c.Target[j] / free
		}
	}
	return n
}

// Obeyed returns the shares that colony c's workers move toward: the targets
// at stability 100, what the people need at 0, and between them in proportion
// (human).
func (w *World) Obeyed(c *Colony) [NumJobs]float64 {
	t := w.needs(c)
	for j := range NumJobs {
		t[j] += c.Stability / 100 * (c.Target[j] - t[j])
	}
	return t
}

// moveWorkers runs monthly: automation sets the targets, the faction in power
// keeps them within its limits, and workers change jobs toward them as far as
// they obey.
func (w *World) moveWorkers(c *Colony) {
	if w.Adrift(c) {
		c.Share = allLife
		return
	}
	if c.Allocation == Automatic {
		c.Target = w.AutoTarget(c)
	} else {
		c.Target = w.limited(c, c.Target) // the needs move
	}
	goal, needs := w.Obeyed(c), w.needs(c)
	// Those who leave a job go first to a need that is not covered. The people
	// see to that themselves, so it does not slow down with unrest.
	var gap, short float64 // shares of the workers in the wrong job, and those of them a need lacks
	var lack [NumJobs]float64
	for j := range NumJobs {
		gap += math.Abs(goal[j]-c.Share[j]) / 2
		if j == JobLifeSupport || j == JobIndulgences {
			lack[j] = max(0, min(goal[j], needs[j])-c.Share[j])
			short += lack[j]
		}
	}
	if gap == 0 {
		return
	}
	fast, slow := 1.0, 1.0 // how much of each part is done this month
	if short > 0 {
		fast = min(1, w.laborSpeed(c, 100)/short)
	}
	if gap > short {
		slow = min(1, w.LaborSpeed(c)/(gap-short))
	}
	for j := range NumJobs {
		d := goal[j] - c.Share[j]
		toNeeds := lack[j]
		if d < 0 {
			toNeeds = d * short / gap // leaves to cover a need
		}
		c.Share[j] += fast*toNeeds + slow*(d-toNeeds)
	}
}

// checkLifeSupport reports when colony c's life support starts to fail.
func (w *World) checkLifeSupport(c *Colony) {
	failing := c.Population() > 0 && w.Met(c, JobLifeSupport) < 1-1e-9 // a target at the need is enough
	if failing && !c.Failing {
		w.event(EventLifeSupport, c.ID, false, "%s: life support covers only %.0f%% of the need; people are dying",
			c.Name, math.Floor(100*w.Met(c, JobLifeSupport)))
	}
	c.Failing = failing
}

// SetAllocationMode sets how colony Colony's job targets are set.
type SetAllocationMode struct {
	Colony ColonyID
	Mode   AutoMode
}

func (c SetAllocationMode) apply(w *World) error {
	col, err := w.colony(c.Colony)
	if err != nil {
		return err
	}
	if c.Mode >= numAutoModes {
		return fmt.Errorf("unknown automation mode %d", c.Mode)
	}
	if col.Allocation = c.Mode; c.Mode == Automatic {
		col.Target = w.AutoTarget(col)
	}
	return nil
}

// AcceptAllocation sets colony Colony's targets to what automation proposes.
type AcceptAllocation struct{ Colony ColonyID }

func (c AcceptAllocation) apply(w *World) error {
	col, err := w.colony(c.Colony)
	if err != nil {
		return err
	}
	col.Target = w.AutoTarget(col)
	return nil
}

// WithTarget returns colony c's job targets with job j set to share. The
// others change in proportion, so that all add up to 1. Locked ones stay,
// which limits what j can get.
func (c *Colony) WithTarget(j Job, share float64) [NumJobs]float64 {
	t := c.Target
	free, room, n := 0.0, 1.0, 0
	for o := range NumJobs {
		switch {
		case o == j:
		case c.Locked[o]:
			room -= t[o]
		default:
			free += t[o]
			n++
		}
	}
	room = max(room, 0)
	if t[j] = min(share, room); n == 0 {
		t[j] = room
	}
	for o := range NumJobs {
		switch {
		case o == j || c.Locked[o]:
		case free > 0:
			t[o] *= (room - t[j]) / free
		default:
			t[o] = (room - t[j]) / float64(n)
		}
	}
	return t
}

// SetJobTarget sets the target share of one job at colony Colony, and changes
// the others as WithTarget does, as far as the faction in power allows. An
// automatic colony turns manual.
type SetJobTarget struct {
	Colony ColonyID
	Job    Job
	Share  float64 // 0 to 1
}

func (c SetJobTarget) apply(w *World) error {
	col, err := w.colony(c.Colony)
	if err != nil {
		return err
	}
	if c.Job >= NumJobs || !(c.Share >= 0 && c.Share <= 1) {
		return fmt.Errorf("bad target %g for job %d", c.Share, c.Job)
	}
	if w.Adrift(col) {
		return fmt.Errorf("%s is away from any world: everybody works in life support", col.Name)
	}
	if col.Locked[c.Job] {
		return fmt.Errorf("%s is locked at %s", c.Job, col.Name)
	}
	col.Target = w.TargetWith(col, c.Job, c.Share)
	if col.Allocation == Automatic {
		col.Allocation = Manual
	}
	return nil
}

// LockJob locks the target of one job at colony Colony, so that changing
// another one leaves it as it is, or unlocks it. Automation ignores locks.
type LockJob struct {
	Colony ColonyID
	Job    Job
	On     bool
}

func (c LockJob) apply(w *World) error {
	col, err := w.colony(c.Colony)
	if err != nil {
		return err
	}
	if c.Job >= NumJobs {
		return fmt.Errorf("unknown job %d", c.Job)
	}
	col.Locked[c.Job] = c.On
	return nil
}

// SetJobWeights sets how the automatic targets split what the needs of
// colony Colony leave.
type SetJobWeights struct {
	Colony             ColonyID
	Industry, Research float64 // 0 or more; both 0 splits evenly
}

func (c SetJobWeights) apply(w *World) error {
	col, err := w.colony(c.Colony)
	if err != nil {
		return err
	}
	if !(c.Industry >= 0 && c.Research >= 0) {
		return fmt.Errorf("bad job weights %g and %g", c.Industry, c.Research)
	}
	col.IndustryWeight, col.ResearchWeight = c.Industry, c.Research
	return nil
}
