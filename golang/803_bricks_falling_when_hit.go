package leetcode

// LeetCode #803 - Bricks Falling When Hit
//
// The hits are undone from the end, and a brick counts as fallen when restoring it reconnects it to the roof.
func hitBricks(grid [][]int, hits [][]int) []int {
	m, n := len(grid), len(grid[0])
	board := make([][]int, m)
	for r := range grid {
		board[r] = append([]int(nil), grid[r]...)
	}
	erased := make([]bool, len(hits))
	for i, hit := range hits {
		r, c := hit[0], hit[1]
		if board[r][c] == 1 {
			erased[i] = true
			board[r][c] = 0
		}
	}
	uf := newBrickUF(m*n + 1)
	roof := m * n
	index := func(r, c int) int { return r*n + c }
	dirs := [4][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}}
	attach := func(r, c int) {
		if r == 0 {
			uf.union(index(r, c), roof)
		}
		for _, d := range dirs {
			nr, nc := r+d[0], c+d[1]
			if nr < 0 || nc < 0 || nr >= m || nc >= n || board[nr][nc] != 1 {
				continue
			}
			uf.union(index(r, c), index(nr, nc))
		}
	}
	for r := 0; r < m; r++ {
		for c := 0; c < n; c++ {
			if board[r][c] == 1 {
				attach(r, c)
			}
		}
	}
	fallen := make([]int, len(hits))
	for i := len(hits) - 1; i >= 0; i-- {
		if !erased[i] {
			continue
		}
		r, c := hits[i][0], hits[i][1]
		before := uf.size(roof)
		board[r][c] = 1
		attach(r, c)
		drop := uf.size(roof) - before - 1
		if drop > 0 {
			fallen[i] = drop
		}
	}
	return fallen
}

type brickUF struct {
	parent []int
	sz     []int
}

func newBrickUF(n int) *brickUF {
	parent := make([]int, n)
	sz := make([]int, n)
	for i := range parent {
		parent[i] = i
		sz[i] = 1
	}
	return &brickUF{parent: parent, sz: sz}
}

func (u *brickUF) find(x int) int {
	for u.parent[x] != x {
		u.parent[x] = u.parent[u.parent[x]]
		x = u.parent[x]
	}
	return x
}

func (u *brickUF) union(a, b int) {
	ra, rb := u.find(a), u.find(b)
	if ra == rb {
		return
	}
	if u.sz[ra] < u.sz[rb] {
		ra, rb = rb, ra
	}
	u.parent[rb] = ra
	u.sz[ra] += u.sz[rb]
}

func (u *brickUF) size(x int) int {
	return u.sz[u.find(x)]
}
