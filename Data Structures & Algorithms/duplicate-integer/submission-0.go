func hasDuplicate(nums []int) bool {
    seen := make(map[int]string)
	for _ , i := range nums {
		_ , ok := seen[i]
		if ok {
			return true 
		}
		seen[i] = "seen"
	}
	return false
}
