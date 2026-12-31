package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"time"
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

func main() {
	fmt.Println("works")
}
