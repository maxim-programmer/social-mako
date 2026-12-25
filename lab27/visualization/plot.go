package visualization

import (
	"fmt"
	"os"
)

func SaveConvergence(
	filename string,
	title string,
	best []float64,
	average []float64,
) error {
	if len(best) == 0 || len(average) == 0 {
		return fmt.Errorf("empty statistics")
	}

	const (
		width  = 900
		height = 500

		left   = 80
		right  = 30
		top    = 60
		bottom = 70
	)

	plotWidth := width - left - right
	plotHeight := height - top - bottom

	minValue := best[0]
	maxValue := best[0]

	for _, values := range [][]float64{best, average} {
		for _, value := range values {
			if value < minValue {
				minValue = value
			}

			if value > maxValue {
				maxValue = value
			}
		}
	}

	padding := (maxValue - minValue) * 0.1

	if padding == 0 {
		padding = 1
	}

	minValue -= padding
	maxValue += padding

	x := func(index int) float64 {
		if len(best) == 1 {
			return left
		}

		return float64(left) +
			float64(index)*float64(plotWidth)/float64(len(best)-1)
	}

	y := func(value float64) float64 {
		return float64(top) +
			(maxValue-value)/(maxValue-minValue)*float64(plotHeight)
	}

	file, err := os.Create(filename)
	if err != nil {
		return err
	}
	defer file.Close()

	fmt.Fprintf(file, `<svg xmlns="http://www.w3.org/2000/svg" width="%d" height="%d" viewBox="0 0 %d %d">`,
		width, height, width, height)

	fmt.Fprintln(file, `<rect width="100%" height="100%" fill="white"/>`)

	fmt.Fprintf(file,
		`<text x="%d" y="30" font-size="20" font-weight="bold">%s</text>`,
		width/2, title,
	)

	for i := 0; i <= 5; i++ {
		value := minValue + float64(i)*(maxValue-minValue)/5
		py := y(value)

		fmt.Fprintf(file,
			`<line x1="%d" y1="%.2f" x2="%d" y2="%.2f" stroke="#dddddd"/>`,
			left, py, width-right, py,
		)

		fmt.Fprintf(file,
			`<text x="%d" y="%.2f" text-anchor="end" font-size="12">%.2f</text>`,
			left-10, py+4, value,
		)
	}

	fmt.Fprintf(file,
		`<line x1="%d" y1="%d" x2="%d" y2="%d" stroke="black"/>`,
		left, top, left, height-bottom,
	)

	fmt.Fprintf(file,
		`<line x1="%d" y1="%d" x2="%d" y2="%d" stroke="black"/>`,
		left, height-bottom, width-right, height-bottom,
	)

	fmt.Fprintf(file,
		`<text x="%d" y="%d" text-anchor="middle" font-size="14">Generation</text>`,
		width/2, height-20,
	)

	fmt.Fprintf(file,
		`<text x="20" y="%d" text-anchor="middle" font-size="14" transform="rotate(-90 20 %d)">Tour length</text>`,
		height/2, height/2,
	)

	labels := []int{0, 25, 50, 75, len(best) - 1}

	for _, index := range labels {
		if index < 0 || index >= len(best) {
			continue
		}

		fmt.Fprintf(file,
			`<text x="%.2f" y="%d" text-anchor="middle" font-size="12">%d</text>`,
			x(index), height-bottom+20, index,
		)
	}

	fmt.Fprintf(file,
		`<polyline fill="none" stroke="#2563eb" stroke-width="2" points="%s"/>`,
		points(best, x, y),
	)

	fmt.Fprintf(file,
		`<polyline fill="none" stroke="#dc2626" stroke-width="2" points="%s"/>`,
		points(average, x, y),
	)

	fmt.Fprintln(file, `<line x1="620" y1="45" x2="650" y2="45" stroke="#2563eb" stroke-width="2"/>`)
	fmt.Fprintln(file, `<text x="660" y="49" font-size="13">Best length</text>`)

	fmt.Fprintln(file, `<line x1="760" y1="45" x2="790" y2="45" stroke="#dc2626" stroke-width="2"/>`)
	fmt.Fprintln(file, `<text x="800" y="49" font-size="13">Average length</text>`)

	fmt.Fprintln(file, `</svg>`)

	return nil
}

func points(
	values []float64,
	x func(int) float64,
	y func(float64) float64,
) string {
	result := ""

	for i, value := range values {
		result += fmt.Sprintf("%.2f,%.2f ", x(i), y(value))
	}

	return result
}

func SaveHistory(
	filename string,
	title string,
	history []float64,
) error {
	if len(history) == 0 {
		return fmt.Errorf("empty history")
	}

	const (
		width  = 900
		height = 500

		left   = 80
		right  = 30
		top    = 60
		bottom = 70
	)

	plotWidth := width - left - right
	plotHeight := height - top - bottom

	minValue := history[0]
	maxValue := history[0]

	for _, value := range history {
		if value < minValue {
			minValue = value
		}

		if value > maxValue {
			maxValue = value
		}
	}

	padding := (maxValue - minValue) * 0.1

	if padding == 0 {
		padding = 1
	}

	minValue -= padding
	maxValue += padding

	x := func(index int) float64 {
		if len(history) == 1 {
			return left
		}

		return float64(left) +
			float64(index)*float64(plotWidth)/float64(len(history)-1)
	}

	y := func(value float64) float64 {
		return float64(top) +
			(maxValue-value)/(maxValue-minValue)*float64(plotHeight)
	}

	file, err := os.Create(filename)
	if err != nil {
		return err
	}
	defer file.Close()

	fmt.Fprintf(file,
		`<svg xmlns="http://www.w3.org/2000/svg" width="%d" height="%d" viewBox="0 0 %d %d">`,
		width, height, width, height,
	)

	fmt.Fprintln(file, `<rect width="100%" height="100%" fill="white"/>`)

	fmt.Fprintf(file,
		`<text x="%d" y="30" text-anchor="middle" font-size="20" font-weight="bold">%s</text>`,
		width/2, title,
	)

	for i := 0; i <= 5; i++ {
		value := minValue + float64(i)*(maxValue-minValue)/5
		py := y(value)

		fmt.Fprintf(file,
			`<line x1="%d" y1="%.2f" x2="%d" y2="%.2f" stroke="#dddddd"/>`,
			left, py, width-right, py,
		)

		fmt.Fprintf(file,
			`<text x="%d" y="%.2f" text-anchor="end" font-size="12">%.2f</text>`,
			left-10, py+4, value,
		)
	}

	fmt.Fprintf(file,
		`<line x1="%d" y1="%d" x2="%d" y2="%d" stroke="black"/>`,
		left, top, left, height-bottom,
	)

	fmt.Fprintf(file,
		`<line x1="%d" y1="%d" x2="%d" y2="%d" stroke="black"/>`,
		left, height-bottom, width-right, height-bottom,
	)

	fmt.Fprintf(file,
		`<text x="%d" y="%d" text-anchor="middle" font-size="14">Iteration</text>`,
		width/2, height-20,
	)

	fmt.Fprintf(file,
		`<text x="20" y="%d" text-anchor="middle" font-size="14" transform="rotate(-90 20 %d)">Best tour length</text>`,
		height/2, height/2,
	)

	labels := []int{0, 49, 99, 149, len(history) - 1}

	for _, index := range labels {
		if index < 0 || index >= len(history) {
			continue
		}

		fmt.Fprintf(file,
			`<text x="%.2f" y="%d" text-anchor="middle" font-size="12">%d</text>`,
			x(index), height-bottom+20, index+1,
		)
	}

	fmt.Fprintf(file,
		`<polyline fill="none" stroke="#2563eb" stroke-width="2" points="%s"/>`,
		points(history, x, y),
	)

	fmt.Fprintln(file, `</svg>`)

	return nil
}

func SaveAnnealingHistory(
	filename string,
	title string,
	current []float64,
	best []float64,
) error {
	if len(current) == 0 || len(best) == 0 {
		return fmt.Errorf("history is empty")
	}

	width := 900
	height := 500

	left := 80.0
	right := 30.0
	top := 60.0
	bottom := 60.0

	plotWidth := float64(width) - left - right
	plotHeight := float64(height) - top - bottom

	minValue := current[0]
	maxValue := current[0]

	for _, values := range [][]float64{current, best} {
		for _, value := range values {
			if value < minValue {
				minValue = value
			}
			if value > maxValue {
				maxValue = value
			}
		}
	}

	if minValue == maxValue {
		minValue--
		maxValue++
	}

	x := func(index int) float64 {
		return left + float64(index)*plotWidth/float64(max(len(current)-1, 1))
	}

	y := func(value float64) float64 {
		return top + (maxValue-value)*plotHeight/(maxValue-minValue)
	}

	currentPoints := annealingPoints(current, x, y)
	bestPoints := annealingPoints(best, x, y)

	file, err := os.Create(filename)
	if err != nil {
		return err
	}
	defer file.Close()

	fmt.Fprintf(file,
		`<svg xmlns="http://www.w3.org/2000/svg" width="%d" height="%d" viewBox="0 0 %d %d">`,
		width, height, width, height,
	)

	fmt.Fprintf(file,
		`<rect width="100%%" height="100%%" fill="white"/>`,
	)

	fmt.Fprintf(file,
		`<text x="%d" y="30" text-anchor="middle" font-size="18">%s</text>`,
		width/2, title,
	)

	for i := 0; i <= 5; i++ {
		gridY := top + float64(i)*plotHeight/5
		value := maxValue - float64(i)*(maxValue-minValue)/5

		fmt.Fprintf(file,
			`<line x1="%.2f" y1="%.2f" x2="%.2f" y2="%.2f" stroke="#dddddd"/>`,
			left, gridY, float64(width)-right, gridY,
		)

		fmt.Fprintf(file,
			`<text x="%.2f" y="%.2f" text-anchor="end" font-size="11">%.2f</text>`,
			left-10, gridY+4, value,
		)
	}

	fmt.Fprintf(file,
		`<line x1="%.2f" y1="%.2f" x2="%.2f" y2="%.2f" stroke="black"/>`,
		left, top, left, float64(height)-bottom,
	)

	fmt.Fprintf(file,
		`<line x1="%.2f" y1="%.2f" x2="%.2f" y2="%.2f" stroke="black"/>`,
		left, float64(height)-bottom, float64(width)-right, float64(height)-bottom,
	)

	fmt.Fprintf(file,
		`<polyline points="%s" fill="none" stroke="#e67e22" stroke-width="1.5"/>`,
		currentPoints,
	)

	fmt.Fprintf(file,
		`<polyline points="%s" fill="none" stroke="#2878d0" stroke-width="2"/>`,
		bestPoints,
	)

	fmt.Fprintf(file,
		`<text x="%.2f" y="%.2f" font-size="12" fill="#e67e22">Current length</text>`,
		left+10, float64(height)-20,
	)

	fmt.Fprintf(file,
		`<text x="%.2f" y="%.2f" font-size="12" fill="#2878d0">Best length</text>`,
		left+150, float64(height)-20,
	)

	fmt.Fprintln(file, "</svg>")

	return nil
}

func annealingPoints(
	values []float64,
	x func(int) float64,
	y func(float64) float64,
) string {
	var result string

	for i, value := range values {
		result += fmt.Sprintf("%.2f,%.2f ", x(i), y(value))
	}

	return result
}
