package main

import (
	"bufio"
	"fmt"
	"os"
	"sort"
	"strings"
)

type Event struct {
	Title string
	Day   string
	Start string
	End   string
	Desc  string
}

func SelectMaxEvents(events []Event) []Event {
	daysOrder := map[string]int{
		"Monday": 1, "Tuesday": 2, "Wednesday": 3, "Thursday": 4, "Friday": 5,
	}

	sort.Slice(events, func(i, j int) bool {
		if events[i].Day != events[j].Day {
			return daysOrder[events[i].Day] < daysOrder[events[j].Day]
		}
		return events[i].End < events[j].End
	})

	var schedule []Event
	lastEndTime := ""
	lastDay := ""

	for _, e := range events {
		if e.Start < "08:00" || e.End > "18:00" {
			continue
		}

		if e.Day != lastDay || e.Start >= lastEndTime {
			schedule = append(schedule, e)
			lastEndTime = e.End
			lastDay = e.Day
		}
	}

	return schedule
}

func parseTime(raw string) string {
	clean := strings.NewReplacer("(", "", ")", "", " ", "").Replace(raw)
	parts := strings.Split(clean, ",")
	if len(parts) != 2 {
		return "00:00"
	}
	return fmt.Sprintf("%02s:%02s", parts[0], parts[1])
}

func loadEvents(filename string) ([]Event, error) {
	file, err := os.Open(filename)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	var events []Event
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || !strings.Contains(line, "\"") {
			continue
		}

		parts := strings.Split(line, "\"")
		if len(parts) < 7 {
			continue
		}

		title := parts[1]
		day := parts[3]
		desc := parts[5]

		timeParts := strings.Split(line, "), (")
		if len(timeParts) < 2 {
			continue
		}

		startRaw := strings.Split(timeParts[0], "),")[0]
		if idx := strings.LastIndex(startRaw, "("); idx != -1 {
			startRaw = startRaw[idx:]
		}
		
		endRaw := "(" + strings.Split(timeParts[1], ")")[0] + ")"

		events = append(events, Event{
			Title: title,
			Day:   day,
			Start: parseTime(startRaw),
			End:   parseTime(endRaw),
			Desc:  desc,
		})
	}
	return events, scanner.Err()
}

func main() {
	events, err := loadEvents("works.txt")
	if err != nil {
		fmt.Printf("Ошибка при чтении файла: %v\n", err)
		return
	}

	schedule := SelectMaxEvents(events)

	fmt.Printf("%-10s | %-13s | %-35s | %s\n", "День", "Время", "Мероприятие", "Описание")
	fmt.Println(strings.Repeat("-", 120))
	for _, e := range schedule {
		timeRange := fmt.Sprintf("%s - %s", e.Start, e.End)
		fmt.Printf("%-10s | %-13s | %-35s | %s\n", e.Day, timeRange, e.Title, e.Desc)
	}
}