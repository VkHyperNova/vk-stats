package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"os"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"
)

/* books */
type Book struct {
	Id        int    `json:"id"`
	Name      string `json:"book"`
	Author    string `json:"author"`
	Pages     string `json:"pages"`
	ReadCount string `json:"readcount"`
	Genre     string `json:"genre"`
	Language  string `json:"language"`
	Opinion   string `json:"opinion"`
	Date      string `json:"date"`
}

type Books struct {
	Books []Book `json:"books"`
}

/* fasting */
type Fast struct {
	ID       int    `json:"id"`
	START    string `json:"start"`
	END      string `json:"end"`
	DURATION string `json:"duration"`
	WEIGHT   string `json:"weight"`
}

type Fastings struct {
	FASTINGS []Fast `json:"fastings"`
}

/* training */
type TrainingItem struct {
	Name  string    `json:"name"`
	Value float64   `json:"value"`
	Date  time.Time `json:"date"`
}

type Training struct {
	Training []TrainingItem `json:"training"`
}

/* walking */
type Walk struct {
	Id       int    `json:"id"` // keep as int
	Distance string `json:"distance"`
	Duration string `json:"duration"`
	Calories string `json:"calories"`
	Date     string `json:"date"`
}

type Walks struct {
	Walks []Walk `json:"walks"`
}

/* quotes */
type Quote struct {
	ID               int    `json:"id"`
	QUOTE            string `json:"quote"`
	AUTHOR           string `json:"author"`
	LANGUAGE         string `json:"language"`
	DATE             string `json:"date"`
	WRITTEN_ON_PAPER bool   `json:"written_on_paper"`
}

type Quotes struct {
	QUOTES []Quote `json:"quotes"` // Slice containing multiple Quote instances.
}

/* finance */
type FinanceItem struct {
	DATE    string  `json:"date"`
	TIME    string  `json:"time"`
	COMMENT string  `json:"comment"`
	VALUE   float64 `json:"value"`
}

type Finance struct {
	Finance []FinanceItem `json:"finance"`
}

/* food */
type Food struct {
	Name    string
	Kcal    float64
	Protein float64
	Carbs   float64
	Fat     float64
	Fiber   float64
	Sugar   float64
	Salt    float64
}

type Log struct {
	Time  time.Time `json:"time"`
	Food  string    `json:"food"`
	Grams float64   `json:"grams"`
}

/* loading */

func Load(source string, target any) error {
	byteValue, err := os.ReadFile(source)

	// No file yet: leave target as it is
	if errors.Is(err, os.ErrNotExist) {
		notice("No data file found at " + source + ", starting empty")
		return nil
	}
	if err != nil {
		return fmt.Errorf("error reading file %s: %w", source, err)
	}

	if err := json.Unmarshal(byteValue, target); err != nil {
		return fmt.Errorf("error parsing JSON from file %s: %w", source, err)
	}

	return nil
}

func notice(msg string) {
	fmt.Println(msg) // replace with your own if you already have one
}

/* parsing helpers */

var (
	yearRe   = regexp.MustCompile(`(19|20)\d\d`)
	numberRe = regexp.MustCompile(`-?\d+([.,]\d+)?`)
)

// yearOf finds the year in a date string; 0 means unknown.
func yearOf(date string) int {
	if year, _, ok := monthOf(date); ok {
		return year
	}
	// no full date, look for a four-digit year
	y, _ := strconv.Atoi(yearRe.FindString(date))
	return y
}

var (
	ymdRe = regexp.MustCompile(`((?:19|20)\d\d)[-./](\d{1,2})[-./]\d{1,2}`)
	dmyRe = regexp.MustCompile(`\d{1,2}[-./](\d{1,2})[-./](\d{4}|\d{2})\b`)
)

// monthOf reads year and month from "2027-01-31", "31.01.2027" or "31.01.27" style dates.
func monthOf(date string) (year, month int, ok bool) {
	var y, m string
	if p := ymdRe.FindStringSubmatch(date); p != nil {
		y, m = p[1], p[2]
	} else if p := dmyRe.FindStringSubmatch(date); p != nil {
		m, y = p[1], p[2]
	} else {
		return 0, 0, false
	}
	year, _ = strconv.Atoi(y)
	if len(y) == 2 {
		year += 2000
	}
	month, _ = strconv.Atoi(m)
	return year, month, month >= 1 && month <= 12
}

// number reads the first number in a string, so "5,2 km" gives 5.2.
func number(s string) float64 {
	n, _ := strconv.ParseFloat(strings.Replace(numberRe.FindString(s), ",", ".", 1), 64)
	return n
}

// hours understands "16:30", "16h30m" and plain numbers.
// plain says how long one unit of a plain number is.
func hours(s string, plain time.Duration) float64 {
	s = strings.ReplaceAll(strings.TrimSpace(s), " ", "")
	if parts := strings.Split(s, ":"); len(parts) > 1 {
		h := number(parts[0]) + number(parts[1])/60
		if len(parts) > 2 {
			h += number(parts[2]) / 3600
		}
		return h
	}
	if d, err := time.ParseDuration(s); err == nil {
		return d.Hours()
	}
	return number(s) * plain.Hours()
}

/* statistics */

const kcalLimit = 2200

type YearStats struct {
	books, pages int

	fasts     int
	fastHours float64

	exercises map[string]float64 // exercise name -> total of all values

	walks int
	km    float64

	quotes int

	dayKcal               map[string]float64 // date -> kcal eaten that day
	unknownFoodLogEntries int
}

type Stats map[int]*YearStats

func (s Stats) year(y int) *YearStats {
	if s[y] == nil {
		s[y] = &YearStats{
			exercises: map[string]float64{},
			dayKcal:   map[string]float64{},
		}
	}
	return s[y]
}

func (s Stats) addBooks(books []Book) {
	for _, b := range books {
		y := s.year(yearOf(b.Date))
		y.books++
		y.pages += int(number(b.Pages))
	}
}

func (s Stats) addFasts(fasts []Fast) {
	for _, f := range fasts {
		y := s.year(yearOf(f.START))
		y.fasts++
		// a plain number such as "3" means days
		y.fastHours += hours(f.DURATION, 24*time.Hour)
	}
}

func (s Stats) addTraining(items []TrainingItem) {
	for _, t := range items {
		year := t.Date.Year()
		if t.Date.IsZero() {
			year = 0
		}
		// "Pushups" and "pushups " are the same exercise
		name := strings.ToLower(strings.TrimSpace(t.Name))
		s.year(year).exercises[name] += t.Value
	}
}

func (s Stats) addWalks(walks []Walk) {
	for _, w := range walks {
		y := s.year(yearOf(w.Date))
		y.walks++
		y.km += number(w.Distance)
	}
}

func (s Stats) addQuotes(quotes []Quote) {
	for _, q := range quotes {
		s.year(yearOf(q.DATE)).quotes++
	}
}

// addFood assumes the Kcal value in Food is per 100 g.
func (s Stats) addFood(foods []Food, logs []Log) {
	byName := map[string]Food{}
	for _, f := range foods {
		byName[strings.ToLower(f.Name)] = f
	}
	for _, l := range logs {
		year := l.Time.Year()
		if l.Time.IsZero() {
			year = 0
		}
		y := s.year(year)
		f, ok := byName[strings.ToLower(l.Food)]
		if !ok {
			y.unknownFoodLogEntries++
			continue
		}
		y.dayKcal[l.Time.Format(time.DateOnly)] += f.Kcal * l.Grams / 100
	}
}

// monthBalance adds up all finance values dated in the given month.
func monthBalance(items []FinanceItem, wantYear int, wantMonth time.Month) float64 {
	balance := 0.0
	for _, f := range items {
		year, month, ok := monthOf(f.DATE)
		if ok && year == wantYear && month == int(wantMonth) {
			balance += f.VALUE
		}
	}
	return balance
}

// unreadableDates counts finance entries whose date could not be read.
func unreadableDates(items []FinanceItem) int {
	count := 0
	for _, f := range items {
		if _, _, ok := monthOf(f.DATE); !ok {
			count++
		}
	}
	return count
}

/* printing */

// ANSI colour codes for the terminal
const (
	green     = "\033[32m"
	red       = "\033[31m"
	reset     = "\033[0m"
	boldGreen = "\033[1;32m"
	boldRed   = "\033[1;31m"

	boldCyan   = "\033[1;36m"
	boldYellow = "\033[1;33m"
)

func sortedKeys[K interface{ ~int | ~string }, V any](m map[K]V) []K {
	keys := make([]K, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	slices.Sort(keys)
	return keys
}

// plain prints a number without needless decimals: 48, 2.5
func plain(v float64) string {
	return strconv.FormatFloat(math.Round(v*100)/100, 'f', -1, 64)
}

// counted writes a number with its word: "1 book", "48 books"
func counted(n int, word string) string {
	if n != 1 {
		word += "s"
	}
	return strconv.Itoa(n) + " " + word
}

// minusDays writes the days over the limit with a minus: "-3 days"
func minusDays(n int) string {
	if n == 0 {
		return "0 days" // no "-0"
	}
	return "-" + counted(n, "day")
}

// signColor is green for a positive number and red for a negative one.
// Zero gets no colour of its own, so it stays yellow like other totals.
func signColor(n int) string {
	switch {
	case n > 0:
		return boldGreen
	case n < 0:
		return boldRed
	}
	return ""
}

// cell is one line of text in a column, possibly coloured.
type cell struct {
	text, color string
}

// section is one app's part of the table: years on the left, totals on the right.
type section struct {
	name           string
	years, allTime []cell
}

var colorRe = regexp.MustCompile("\x1b\\[[0-9;]*m")

// visible is the width of a text on screen, without its colour codes.
func visible(s string) int {
	return utf8.RuneCountInString(colorRe.ReplaceAllString(s, ""))
}

// pad fills a cell to the width, then colours it, so the borders stay straight.
func (c cell) pad(width int, alignRight bool) string {
	gap := strings.Repeat(" ", width-visible(c.text))
	text := c.text
	if c.color != "" {
		text = c.color + text + reset
	}
	if alignRight {
		return gap + text
	}
	return text + gap
}

// printCentered prints a coloured heading in the middle of a table line.
func printCentered(text, color string, width int) {
	gap := width - utf8.RuneCountInString(text)
	before, after := strings.Repeat(" ", gap/2), strings.Repeat(" ", gap-gap/2)
	fmt.Printf("│ %s%s%s%s%s │\n", before, color, text, reset, after)
}

// printTable draws one table with two equal columns under each section name.
func printTable(title string, sections []section) {
	column := utf8.RuneCountInString(title)
	for _, sec := range sections {
		column = max(column, utf8.RuneCountInString(sec.name))
		for _, c := range slices.Concat(sec.years, sec.allTime) {
			column = max(column, visible(c.text))
		}
	}
	full := 2*column + 3
	line := strings.Repeat("─", column+2)
	across := line + "─" + line

	fmt.Printf("\n┌%s┐\n", across)
	printCentered(title, boldYellow, full)
	for i, sec := range sections {
		// close the columns of the section above, if there is one
		join := "─"
		if i > 0 {
			join = "┴"
		}
		fmt.Printf("├%s%s%s┤\n", line, join, line)
		printCentered(sec.name, boldCyan, full)
		fmt.Printf("├%s┬%s┤\n", line, line)
		fmt.Printf("│ %s │ %s │\n", cell{text: "Year"}.pad(column, false), cell{text: "Total"}.pad(column, true))
		fmt.Printf("├%s┼%s┤\n", line, line)
		for n := range max(len(sec.years), len(sec.allTime)) {
			var left, right cell
			if n < len(sec.years) {
				left = sec.years[n]
			}
			if n < len(sec.allTime) {
				right = sec.allTime[n]
				if right.color == "" {
					right.color = boldYellow // totals without their own colour
				}
			}
			fmt.Printf("│ %s │ %s │\n", left.pad(column, false), right.pad(column, true))
		}
	}
	fmt.Printf("└%s┴%s┘\n", line, line)
}

// dayCounts splits the logged days into those within the limit and those over it.
func (y *YearStats) dayCounts() (under, over int) {
	for _, kcal := range y.dayKcal {
		if math.Round(kcal) <= kcalLimit {
			under++
		} else {
			over++
		}
	}
	return under, over
}

// total adds all years together.
func (s Stats) total() *YearStats {
	t := &YearStats{
		exercises: map[string]float64{},
		dayKcal:   map[string]float64{},
	}
	for _, y := range s {
		t.books += y.books
		t.pages += y.pages
		t.fasts += y.fasts
		t.fastHours += y.fastHours
		for name, v := range y.exercises {
			t.exercises[name] += v
		}
		t.walks += y.walks
		t.km += y.km
		t.quotes += y.quotes
		for day, kcal := range y.dayKcal {
			t.dayKcal[day] += kcal
		}
	}
	return t
}

// yearCells builds the left column. The year is written on its first line only.
func (s Stats) yearCells(lines func(*YearStats) []cell) []cell {
	var cells []cell
	for _, year := range sortedKeys(s) {
		label := strconv.Itoa(year)
		if year == 0 {
			label = "????" // no readable date
		}
		for i, c := range lines(s[year]) {
			if i > 0 {
				label = "    "
			}
			// colour only the numbers, not the year
			if c.color != "" {
				c.text = c.color + c.text + reset
			}
			cells = append(cells, cell{text: label + "  " + c.text})
		}
	}
	if len(cells) == 0 {
		cells = []cell{{text: "-"}}
	}
	return cells
}

func (s Stats) Print() {
	if len(s) == 0 {
		fmt.Println("No data yet.")
		return
	}
	all := s.total()
	allUnder, allOver := all.dayCounts()

	books := s.yearCells(func(y *YearStats) []cell {
		if y.books == 0 {
			return nil
		}
		return []cell{{fmt.Sprintf("+%s (+%s)", counted(y.books, "book"), counted(y.pages, "page")), green}}
	})

	fasting := s.yearCells(func(y *YearStats) []cell {
		if y.fasts == 0 {
			return nil
		}
		return []cell{{fmt.Sprintf("+%s (+%s days)", counted(y.fasts, "fast"), plain(y.fastHours/24)), green}}
	})

	training := s.yearCells(func(y *YearStats) []cell {
		var cells []cell
		for _, name := range sortedKeys(y.exercises) {
			cells = append(cells, cell{"+" + plain(y.exercises[name]) + " " + name, green})
		}
		return cells
	})
	var allTraining []cell
	for _, name := range sortedKeys(all.exercises) {
		allTraining = append(allTraining, cell{text: plain(all.exercises[name]) + " " + name})
	}

	walking := s.yearCells(func(y *YearStats) []cell {
		if y.walks == 0 {
			return nil
		}
		return []cell{{fmt.Sprintf("+%s (+%s km)", counted(y.walks, "walk"), plain(y.km)), green}}
	})

	quotes := s.yearCells(func(y *YearStats) []cell {
		if y.quotes == 0 {
			return nil
		}
		return []cell{{"+" + counted(y.quotes, "quote"), green}}
	})

	food := s.yearCells(func(y *YearStats) []cell {
		var cells []cell
		under, over := y.dayCounts()
		if under+over > 0 {
			cells = append(cells,
				cell{fmt.Sprintf("+%s up to %d kcal", counted(under, "day"), kcalLimit), green},
				cell{fmt.Sprintf("%s over %d kcal", minusDays(over), kcalLimit), red})
		}
		if y.unknownFoodLogEntries > 0 {
			cells = append(cells, cell{fmt.Sprintf("+%d unknown food entries", y.unknownFoodLogEntries), red})
		}
		return cells
	})

	printTable("VK-STATS", []section{
		{"VK-BOOKS", books, []cell{{text: fmt.Sprintf("%s (%s)", counted(all.books, "book"), counted(all.pages, "page"))}}},
		{"FASTING", fasting, []cell{{text: fmt.Sprintf("%s (%s days)", counted(all.fasts, "fast"), plain(all.fastHours/24))}}},
		{"TRAINING", training, allTraining},
		{"WALKING", walking, []cell{{text: fmt.Sprintf("%s (%s km)", counted(all.walks, "walk"), plain(all.km))}}},
		{"VK-QUOTES", quotes, []cell{{text: counted(all.quotes, "quote")}}},
		{"FOOD", food, []cell{
			{fmt.Sprintf("%s up to %d kcal", counted(allUnder, "day"), kcalLimit), boldGreen},
			{fmt.Sprintf("%s over %d kcal", minusDays(allOver), kcalLimit), boldRed},
			{fmt.Sprintf("difference: %d", allUnder-allOver), signColor(allUnder - allOver)},
		}},
	})
}

// printMoney prints a balance in green, or in red when it is below zero.
func printMoney(label string, v float64) {
	color := green
	if v < 0 {
		color = red
	}
	fmt.Printf("%s: %s%+.2f%s\n", label, color, v, reset)
}

func main() {
	var (
		books    Books
		fastings Fastings
		training Training
		walks    Walks
		quotes   Quotes
		finance  Finance
		foods    []Food
		logs     []Log
	)

	// Change these to your real file names.
	files := []struct {
		path   string
		target any
	}{
		{"DATABASES/BOOKS/books.json", &books},
		{"DATABASES/FASTING/fasting.json", &fastings},
		{"DATABASES/TRAINING/training.json", &training},
		{"DATABASES/WALKINGS/walkings.json", &walks},
		{"DATABASES/QUOTES/quotes.json", &quotes},
		{"DATABASES/FINANCE/finance.json", &finance},
		{"DATABASES/FOOD/foods.json", &foods},
		{"DATABASES/FOOD/logs.json", &logs},
	}

	for _, f := range files {
		if err := Load(f.path, f.target); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	}

	stats := Stats{}
	stats.addBooks(books.Books)
	stats.addFasts(fastings.FASTINGS)
	stats.addTraining(training.Training)
	stats.addWalks(walks.Walks)
	stats.addQuotes(quotes.QUOTES)
	stats.addFood(foods, logs)
	stats.Print()

	now := time.Now()
	// start from the 1st, so that going back one month never skips a month
	current := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, now.Location())
	previous := current.AddDate(0, -1, 0)

	fmt.Println("\n" + boldCyan + "FINANCE" + reset)
	for _, m := range []time.Time{current, previous} {
		balance := monthBalance(finance.Finance, m.Year(), m.Month())
		printMoney(fmt.Sprintf("Money balance for %s %d", m.Month(), m.Year()), balance)
	}
	total := 0.0
	for _, f := range finance.Finance {
		total += f.VALUE
	}
	// the total is bold yellow and has no + sign
	fmt.Println(strings.Repeat("─", 40))
	fmt.Printf("Total money balance: %s%.2f%s\n", boldYellow, total, reset)
	if skipped := unreadableDates(finance.Finance); skipped > 0 {
		fmt.Printf("%d finance entries have an unreadable date and were skipped\n", skipped)
	}
}
