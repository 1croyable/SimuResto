package engine

import "time"

const breakLead = 5 * time.Minute

func (g *Game) breakEnd() time.Duration {
	settings := g.World.Settings
	return min(settings.DinnerArrivals.Start, settings.Dinner.Open) - breakLead
}

// CanSkipBreak is true when lunch is over, the restaurant is empty and dinner has not started.
func (g *Game) CanSkipBreak() bool {
	if g.done {
		return false
	}
	now := g.World.Settings.StartTime + g.World.TimePassed
	if now < g.World.Settings.Lunch.Close || now >= g.breakEnd() {
		return false
	}
	return g.snapshot.Metrics.Active == 0 && g.snapshot.Metrics.Scheduled == 0
}

// SkipBreak moves the clock to just before dinner.
func (g *Game) SkipBreak() {
	if !g.CanSkipBreak() {
		return
	}
	g.World.TimePassed = g.breakEnd() - g.World.Settings.StartTime
	g.engine.UpdateOperatingPhase(g.World)
	g.snapshot = g.engine.buildSnapshot(g.World, g.done, g.snapshot)
}
