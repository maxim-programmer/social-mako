package data

import "fmt"

const EventCount = 12000

type Event struct {
	EventID   string
	UserID    string
	Duration  int
	Timestamp int
	Path      string
}

func GenerateEvents() []Event {
	rng := newRandom(2026)

	paths := []string{
		"/search",
		"/catalog",
		"/profile",
		"/checkout",
		"/news",
	}

	events := make([]Event, 0, EventCount)

	for i := 0; i < EventCount; i++ {
		var userNum int

		if rng.random() < 0.40 {
			userNum = int(rng.randrange(24))
		} else {
			userNum = int(rng.randint(24, 2023))
		}

		var duration int

		if rng.random() < 0.92 {
			duration = rng.randint(30, 450)
		} else {
			duration = rng.randint(800, 3500)
		}

		events = append(events, Event{
			EventID:   fmt.Sprintf("evt_%05d", i),
			UserID:    fmt.Sprintf("user_%04d", userNum),
			Duration:  duration,
			Timestamp: i,
			Path:      rng.choice(paths),
		})
	}

	return events
}
