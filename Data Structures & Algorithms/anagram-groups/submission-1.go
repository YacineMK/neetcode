func CalculateKeyVal(s string) [26]int {
    var result [26]int

    for _, value := range s {
        result[value-'a']++
    }

    return result
}

func groupAnagrams(strs []string) [][]string {
	m := make(map[[26]int][]int)
	result := make([][]string,0)
	for index , value := range strs {
		tmp := CalculateKeyVal(value)
		m[tmp] = append(m[tmp], index)
	}

    for _, group := range m {
    words := make([]string, 0)

    for _, index := range group {
        words = append(words, strs[index])
    }
    result = append(result, words)
    }

    return result
	
}
