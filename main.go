package main

import "sort"

type Player struct {
	Name    string
	Goals   int
	Misses  int
	Assists int
	Rating  float64
}

func (p *Player) calculateRating() float64 {
	if p.Misses > 0 {
		p.Rating = (float64(p.Goals) + float64(p.Assists)/2.0) / float64(p.Misses)
	} else {
		p.Rating = float64(p.Goals) + float64(p.Assists)/2.0
	}
	return p.Rating
}

func NewPlayer(name string, goals, misses, assists int) Player {
	player := Player{
		Name:    name,
		Goals:   goals,
		Misses:  misses,
		Assists: assists,
	}
	player.calculateRating()
	return player
}

func goalsSort(players []Player) []Player {
	sort.Slice(players, func(i, j int) bool {
		// Если голы не равны, сортируем по убыванию голов (>)
		if players[i].Goals != players[j].Goals {
			return players[i].Goals > players[j].Goals
		}
		// Если голы равны, сортируем по имени по алфавиту (<)
		return players[i].Name < players[j].Name
	})
	return players // Возвращаем отсортированный срез
}

func ratingSort(players []Player) []Player {
	sort.Slice(players, func(i, j int) bool {
		if players[i].Rating != players[j].Rating {
			return players[i].Rating > players[j].Rating
		}
		return players[i].Name < players[j].Name
	})
	return players
}

func gmSort(players []Player) []Player {
	sort.Slice(players, func(i, j int) bool {
		var gmI float64
		if players[i].Misses == 0 {
			gmI = float64(players[i].Goals)
		} else {
			gmI = float64(players[i].Goals) / float64(players[i].Misses)
		}

		var gmJ float64
		if players[j].Misses == 0 {
			gmJ = float64(players[j].Goals)
		} else {
			gmJ = float64(players[j].Goals) / float64(players[j].Misses)
		}
		if gmI != gmJ {
			return gmI > gmJ
		}
		return players[i].Name < players[j].Name
	})
	return players
}
