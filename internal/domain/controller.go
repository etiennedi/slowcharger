package domain

import "fmt"

// Controller decides what to do this tick.
type Controller struct {
	DesiredMinSoC float64
}

func (c *Controller) Decide(s State) Decision {
	desired := c.DesiredMinSoC
	actual := s.ActualSoC
	current := s.CurrentMinSoC

	// Case 1: we're already enforcing >= desired
	if current >= desired {
		return Decision{
			ShouldUpdate: false,
			Reason:       fmt.Sprintf("current min soc (%f) already >= desired (%f)", current, desired),
		}
	}

	// We want to raise it, but we must cap it.
	// Step 1: naive target is "desired"
	target := desired

	// Step 2: hard cap is "actual + 1". This is to prevent charging from grid if
	// the delta between actual and min is too large.
	maxAllowed := actual + 1.0
	if target > maxAllowed {
		target = maxAllowed
	}

	// Step 3: Don't spam writes if no effective change
	if target <= current {
		return Decision{
			ShouldUpdate: false,
			Reason:       "target capped below or equal to current",
		}
	}

	return Decision{
		ShouldUpdate: true,
		NewMinSoC:    target,
		Reason:       fmt.Sprintf("raising min soc toward desired (%f), capped by actual+1 (%f), previous was: %f", desired, target, current),
	}
}
