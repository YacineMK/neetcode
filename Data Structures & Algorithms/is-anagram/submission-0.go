func isAnagram(s string, t string) bool {
	seen:= make(map[rune]int)
	if len(s) != len(t) {
		return false
	}
	for _ , i := range s {
		seen[i]++
	}
	for _ ,i := range t {
		seen[i]--
		if seen[i] == 0 {
			delete(seen, i)
		}
	}
	if len(seen) != 0 {
		return false
	}
	return true
}
