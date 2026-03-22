package xp

type levelThreshold struct {
	Name  string
	MinXP int
}

var thresholds = []levelThreshold{
	{"beginner", 0},
	{"intermediate", 500},
	{"advanced", 1500},
	{"expert", 3500},
	{"master", 7000},
}

// Level returns the level name and progress percentage (0-100) toward the next level.
func Level(points int) (name string, progress int) {
	idx := 0
	for i, t := range thresholds {
		if points >= t.MinXP {
			idx = i
		}
	}

	name = thresholds[idx].Name

	if idx == len(thresholds)-1 {
		return name, 100
	}

	cur := thresholds[idx].MinXP
	next := thresholds[idx+1].MinXP
	progress = (points - cur) * 100 / (next - cur)
	return name, progress
}
