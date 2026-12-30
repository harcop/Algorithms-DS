package leetcode

import "sort"

// LeetCode #1244 - Design A Leaderboard
//
// Each player keeps a running score, and a top query sums the highest scores currently on the board.
type Leaderboard struct {
	scores map[int]int
}

func NewLeaderboard() *Leaderboard {
	return &Leaderboard{scores: map[int]int{}}
}

func (l *Leaderboard) AddScore(playerId int, score int) {
	l.scores[playerId] += score
}

func (l *Leaderboard) Top(K int) int {
	values := make([]int, 0, len(l.scores))
	for _, score := range l.scores {
		values = append(values, score)
	}
	sort.Sort(sort.Reverse(sort.IntSlice(values)))
	total := 0
	for i := 0; i < K; i++ {
		total += values[i]
	}
	return total
}

func (l *Leaderboard) Reset(playerId int) {
	delete(l.scores, playerId)
}
