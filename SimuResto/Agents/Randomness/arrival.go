package randomness

import (
	"fmt"
	"math"
	"math/rand/v2"
	"time"
)

// describes when the students of one meal period arrive, in time-of-day durations
type ArrivalWindow struct {
	Count                 int
	Start, End, Peak      time.Duration
	SigmaLeft, SigmaRight time.Duration
	UniformRatio          float64
}

type arrivalSession struct {
	config    ArrivalWindow
	remaining int
}

type ArrivalProcess struct {
	sessions [2]arrivalSession
}

func NewArrivalProcess(windows [2]ArrivalWindow, start time.Duration) (*ArrivalProcess, error) {
	p := &ArrivalProcess{}
	for i, w := range windows {
		if w.Count < 0 ||
			w.Start < 0 ||
			w.Peak <= w.Start ||
			w.Peak >= w.End ||
			w.SigmaLeft <= 0 ||
			w.SigmaRight <= 0 ||
			math.IsNaN(w.UniformRatio) ||
			w.UniformRatio < 0 || w.UniformRatio > 1 {
			return nil, fmt.Errorf("invalid arrival window %d", i)
		}

		if i == 1 && windows[0].End > w.Start {
			return nil, fmt.Errorf("lunch and dinner arrival windows overlap")
		}
		// If a simulation starts partway through the window, skip past arrivals.
		p.sessions[i] = arrivalSession{
			config:    w,
			remaining: drawBinomial(w.Count, 1-arrivalCDF(w, start)),
		}
	}
	return p, nil
}

// how many people will arrive next step? -> lunch[0] dinner[1]
func (p *ArrivalProcess) Next(from, to time.Duration) [2]int {
	var counts [2]int
	if to <= from {
		return counts
	}
	for i := range p.sessions {
		s := &p.sessions[i]
		before, after := arrivalCDF(s.config, from), arrivalCDF(s.config, to)
		arrived := drawBinomial(s.remaining, conditionalProbability(before, after))
		s.remaining -= arrived
		counts[i] = arrived
	}
	return counts
}

func conditionalProbability(before, after float64) float64 {
	if before >= 1 {
		return 0
	}
	return max(0, min(1, (after-before)/(1-before)))
}

// F(t) = P(T <= t),  T is a student's arrival time between Start and End.
// uniform background + truncated asymmetric Gaussian.
func arrivalCDF(w ArrivalWindow, t time.Duration) float64 {
	if t <= w.Start {
		return 0
	}
	if t >= w.End {
		return 1
	}

	uniform := float64(t-w.Start) / float64(w.End-w.Start)

	gaussian := gaussianArea(w, w.Start, t) /
		gaussianArea(w, w.Start, w.End)

	return max(0, min(1,
		w.UniformRatio*uniform+
			(1-w.UniformRatio)*gaussian,
	))
}

func gaussianArea(w ArrivalWindow, from, to time.Duration) float64 {
	if from >= to {
		return 0
	}
	piece := func(a, b, spread time.Duration) float64 {
		if a >= b {
			return 0
		}
		sigma := float64(spread)
		center := float64(w.Peak)
		return sigma * math.Sqrt(math.Pi/2) * (math.Erf((float64(b)-center)/(sigma*math.Sqrt2)) -
			math.Erf((float64(a)-center)/(sigma*math.Sqrt2)))
	}
	return piece(from, min(to, w.Peak), w.SigmaLeft) +
		piece(max(from, w.Peak), to, w.SigmaRight)
}

// Draw a binomial sample using geometric jumps; efficient for tiny tick probabilities.
func drawBinomial(n int, probability float64) int {
	if n <= 0 || probability <= 0 {
		return 0
	}
	if probability >= 1 {
		return n
	}
	if probability > 0.5 {
		return n - drawBinomial(n, 1-probability)
	}
	logFailure := math.Log1p(-probability)
	seen, successes := 0, 0
	for seen < n {
		failures := math.Floor(math.Log1p(-rand.Float64()) / logFailure)
		if failures >= float64(n-seen) {
			break
		}
		seen += int(failures) + 1
		successes++
	}
	return successes
}
