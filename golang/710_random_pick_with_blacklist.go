package leetcode

// LeetCode #710 - Random Pick with Blacklist
//
// Blacklisted values inside the allowed prefix are swapped with valid values that sit past it.
type BlacklistPicker struct {
	bound int
	remap map[int]int
	rng   uint64
}

func NewBlacklistPicker(n int, blacklist []int) *BlacklistPicker {
	blocked := make(map[int]struct{}, len(blacklist))
	for _, value := range blacklist {
		blocked[value] = struct{}{}
	}
	bound := n - len(blacklist)
	remap := make(map[int]int)
	next := bound
	for _, value := range blacklist {
		if value >= bound {
			continue
		}
		for {
			if _, ok := blocked[next]; !ok {
				break
			}
			next++
		}
		remap[value] = next
		next++
	}
	return &BlacklistPicker{bound: bound, remap: remap, rng: 0x9e3779b97f4a7c15}
}

func (p *BlacklistPicker) Pick() int {
	choice := int(p.nextRand() % uint64(p.bound))
	if mapped, ok := p.remap[choice]; ok {
		return mapped
	}
	return choice
}

func (p *BlacklistPicker) nextRand() uint64 {
	p.rng = p.rng*6364136223846793005 + 1
	return p.rng
}
