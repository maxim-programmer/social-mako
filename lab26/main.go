package main

import (
	"lab6/data"
	"lab6/experiments"
)

func main() {
	events := data.GenerateEvents()

	experiments.Task1(events)
	experiments.Task2(events)
	experiments.Task3(events)
	experiments.Task4(events)
	experiments.Task5(events)
}