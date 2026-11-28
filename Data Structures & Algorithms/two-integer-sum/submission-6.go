func twoSum(nums []int, target int) []int {
    seen := make(map[int]int)

    for i, v := range nums {
        seen[v] = i
    }

    for i:= range nums {
        missVal := target - nums[i]

        if j, ok := seen[missVal]; ok && j != i {
            return []int{i, j}
        }
    }

    return []int{}
}