package leetcode

// LeetCode #1286 - Iterator for Combination
//
// Every combination of the requested length is generated in lexicographical order, and the iterator walks that list.
type CombinationIterator struct {
	combinations []string
	index        int
}

func NewCombinationIterator(characters string, combinationLength int) *CombinationIterator {
	iterator := &CombinationIterator{}
	var build func(int, []byte)
	build = func(start int, current []byte) {
		if len(current) == combinationLength {
			iterator.combinations = append(iterator.combinations, string(current))
			return
		}
		for i := start; i < len(characters); i++ {
			build(i+1, append(current, characters[i]))
		}
	}
	build(0, nil)
	return iterator
}

func (c *CombinationIterator) Next() string {
	value := c.combinations[c.index]
	c.index++
	return value
}

func (c *CombinationIterator) HasNext() bool {
	return c.index < len(c.combinations)
}
