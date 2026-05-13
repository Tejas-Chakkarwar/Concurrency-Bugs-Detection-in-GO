package internal

// Sweep generates every combination of conditions from a config.
func Sweep(cfg *ExperimentConfig) []Condition {
	var out []Condition
	for _, p := range cfg.Conditions.GOMAXPROCS {
		for _, g := range cfg.Conditions.Goroutines {
			for _, i := range cfg.Conditions.Iterations {
				for _, r := range cfg.Conditions.RaceDetector {
					out = append(out, Condition{
						GOMAXPROCS:   p,
						Goroutines:   g,
						Iterations:   i,
						RaceDetector: r,
					})
				}
			}
		}
	}
	return out
}
