func twoSum(nums []int, target int) []int {
    seen := make(map[int]int)

    for i, v := range nums {
        missVal := target - v

        if j, ok := seen[missVal]; ok {
            return []int{j, i}
        }

        seen[v] = i
    }

    return []int{}
}