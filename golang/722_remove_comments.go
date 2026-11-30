package leetcode

// LeetCode #722 - Remove Comments
//
// A line comment ends the line, and a block comment hides everything until its closer, even across lines.
func removeComments(source []string) []string {
	var out []string
	var current []byte
	block := false
	for _, line := range source {
		for i := 0; i < len(line); {
			if block {
				if i+1 < len(line) && line[i] == '*' && line[i+1] == '/' {
					block = false
					i += 2
					continue
				}
				i++
				continue
			}
			if i+1 < len(line) && line[i] == '/' && line[i+1] == '/' {
				break
			}
			if i+1 < len(line) && line[i] == '/' && line[i+1] == '*' {
				block = true
				i += 2
				continue
			}
			current = append(current, line[i])
			i++
		}
		if !block && len(current) > 0 {
			out = append(out, string(current))
			current = nil
		}
	}
	return out
}
