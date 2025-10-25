package main

import (
	"fmt"
	"game-theory/strategies"
	"math/rand"
	"sort"
)

type stats struct {
	history      []strategies.Move
	score        int
	roundsPlayed int
}

func main() {
	fmt.Println("Starting Simulation...")
	fmt.Println("-------------------------")
	strategiesList := []strategies.Strategy{
		strategies.AlwaysCooperate{},
		strategies.TitForTat{},
		strategies.Alternate{},
		strategies.Freidman{},
		strategies.Joss{},
		strategies.Graaskamp{},
		strategies.Axelrod{},
		strategies.Tester{},
	}

	statsmap := make(map[string]stats)
	for _, v := range strategiesList {
		statsmap[v.Name()] = stats{}
	}

	for i := range strategiesList {
		for j := i + 1; j < len(strategiesList); j++ {
			ft := strategiesList[i]
			st := strategiesList[j]

			if i == j {
				continue
			} else {
				// Generate random rounds between 150-250 (averaging 200)
				rounds := 150 + rand.Intn(101)
				fs, ss := PlayRound(ft, st, rounds)

				//update first stategy's stats
				oldfirststats := statsmap[ft.Name()]
				oldfirststats.score += fs.score
				oldfirststats.roundsPlayed += fs.roundsPlayed
				statsmap[ft.Name()] = oldfirststats

				//update second stategy's stats
				oldsecondstats := statsmap[st.Name()]
				oldsecondstats.score += ss.score
				oldsecondstats.roundsPlayed += ss.roundsPlayed
				statsmap[st.Name()] = oldsecondstats
			}
		}
	}

	displaystats(statsmap)
}

func PlayRound(i, j strategies.Strategy, rounds int) (stats, stats) {
	firstStats := stats{}
	secondStats := stats{}

	for range rounds {
		firstMove := i.NextMove(firstStats.history, secondStats.history)
		secondMove := j.NextMove(secondStats.history, firstStats.history)

		fs, ss := calcScore(firstMove, secondMove)

		firstStats.score += fs
		firstStats.history = append(firstStats.history, firstMove)
		firstStats.roundsPlayed += 1

		secondStats.score += ss
		secondStats.history = append(secondStats.history, secondMove)
		secondStats.roundsPlayed += 1
	}
	fmt.Printf("%s vs %s (%d rounds) - %s: %d, %s: %d\n",
		i.Name(), j.Name(), rounds, i.Name(), firstStats.score, j.Name(), secondStats.score)
	fmt.Println("-------------------------")

	return firstStats, secondStats
}

func calcScore(i, j strategies.Move) (fs, ss int) {

	if i == j && i == strategies.Cooperate {
		return 3, 3
	} else if i == strategies.Cooperate {
		return 0, 5
	} else if j == strategies.Cooperate {
		return 5, 0
	} else {
		return 1, 1
	}
}

func displaystats(stmap map[string]stats) {
	type dispstruct struct {
		name         string
		totalScore   int
		avgScore     float64
		roundsPlayed int
		matches      int
	}
	stslice := []dispstruct{}
	for k, v := range stmap {
		numMatches := v.roundsPlayed / 200 // Approximate number of matches
		if numMatches == 0 {
			numMatches = 1
		}
		avgscore := float64(v.score) / float64(v.roundsPlayed)
		stslice = append(stslice, dispstruct{
			name:         k,
			totalScore:   v.score,
			avgScore:     avgscore,
			roundsPlayed: v.roundsPlayed,
			matches:      numMatches,
		})
	}
	sort.Slice(stslice, func(i, j int) bool {
		return stslice[i].avgScore > stslice[j].avgScore
	})
	fmt.Println("\nFinal Stats (sorted by average score per round)")
	fmt.Println("=================================================")
	for _, v := range stslice {
		fmt.Printf("%-20s Total Score: %5d | Avg/Round: %.3f | Rounds: %d | Matches: %d\n",
			v.name, v.totalScore, v.avgScore, v.roundsPlayed, v.matches)
	}
}
