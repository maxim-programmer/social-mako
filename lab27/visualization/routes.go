package visualization

import (
	"fmt"
	"lab7/tsp"
	"os"
)

func SaveRouteComparison(
	filename string,
	cities []tsp.City,
	routes [][]int,
	names []string,
) error {
	if len(cities) == 0 {
		return fmt.Errorf("cities list is empty")
	}

	if len(routes) != len(names) {
		return fmt.Errorf("routes and names count mismatch")
	}

	width := 1200.0
	height := 850.0
	margin := 100.0

	minX, maxX := cities[0].X, cities[0].X
	minY, maxY := cities[0].Y, cities[0].Y

	for _, city := range cities {
		if city.X < minX {
			minX = city.X
		}
		if city.X > maxX {
			maxX = city.X
		}
		if city.Y < minY {
			minY = city.Y
		}
		if city.Y > maxY {
			maxY = city.Y
		}
	}

	rangeX := maxX - minX
	rangeY := maxY - minY

	if rangeX == 0 || rangeY == 0 {
		return fmt.Errorf("invalid city coordinates")
	}

	scaleX := (width - 2*margin) / rangeX
	scaleY := (height - 2*margin) / rangeY

	scale := scaleX
	if scaleY < scale {
		scale = scaleY
	}

	mapWidth := rangeX * scale
	mapHeight := rangeY * scale

	offsetX := (width - mapWidth) / 2
	offsetY := (height - mapHeight) / 2

	x := func(value float64) float64 {
		return offsetX + (value-minX)*scale
	}

	y := func(value float64) float64 {
		return height - offsetY - (value-minY)*scale
	}

	colors := []string{
		"#2878d0",
		"#e67e22",
		"#269b65",
	}

	file, err := os.Create(filename)
	if err != nil {
		return err
	}
	defer file.Close()

	fmt.Fprintf(
		file,
		`<svg xmlns="http://www.w3.org/2000/svg" width="%.0f" height="%.0f" viewBox="0 0 %.0f %.0f">`,
		width,
		height,
		width,
		height,
	)

	fmt.Fprintln(file, `<rect width="100%" height="100%" fill="white"/>`)

	fmt.Fprintf(
		file,
		`<text x="%.0f" y="40" text-anchor="middle" font-size="24" font-family="Arial">Best routes for 20 cities</text>`,
		width/2,
	)

	for i, route := range routes {
		if len(route) != len(cities) {
			return fmt.Errorf("route %d has invalid length", i)
		}

		for _, cityIndex := range route {
			if cityIndex < 0 || cityIndex >= len(cities) {
				return fmt.Errorf("route %d contains invalid city index", i)
			}
		}

		fmt.Fprint(file, `<polyline points="`)

		for _, cityIndex := range route {
			city := cities[cityIndex]
			fmt.Fprintf(
				file,
				"%.2f,%.2f ",
				x(city.X),
				y(city.Y),
			)
		}

		first := cities[route[0]]

		fmt.Fprintf(
			file,
			"%.2f,%.2f",
			x(first.X),
			y(first.Y),
		)

		fmt.Fprintf(
			file,
			`" fill="none" stroke="%s" stroke-width="2.5" stroke-linejoin="round" stroke-linecap="round" opacity="0.75"/>`,
			colors[i%len(colors)],
		)
	}

	for i, city := range cities {
		fmt.Fprintf(
			file,
			`<circle cx="%.2f" cy="%.2f" r="6" fill="#222222"/>`,
			x(city.X),
			y(city.Y),
		)

		fmt.Fprintf(
			file,
			`<text x="%.2f" y="%.2f" font-size="14" font-family="Arial" dx="9" dy="-9">%d</text>`,
			x(city.X),
			y(city.Y),
			i,
		)
	}

	for i, name := range names {
		legendY := 80 + float64(i)*32

		fmt.Fprintf(
			file,
			`<line x1="850" y1="%.2f" x2="890" y2="%.2f" stroke="%s" stroke-width="3"/>`,
			legendY,
			legendY,
			colors[i%len(colors)],
		)

		fmt.Fprintf(
			file,
			`<text x="900" y="%.2f" font-size="15" font-family="Arial">%s</text>`,
			legendY+5,
			name,
		)
	}

	fmt.Fprintln(file, "</svg>")

	return nil
}
