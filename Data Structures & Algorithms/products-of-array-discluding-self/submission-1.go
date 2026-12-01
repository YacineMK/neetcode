func productExceptSelf(nums []int) []int {
    n := len(nums)
    output := make([]int, n)

    prefSlice := make([]int, n)
    suffSlice := make([]int, n)

    prefSlice[0], suffSlice[n-1] = 1, 1

    for i := 1; i < n; i++ {
        prefSlice[i] = nums[i-1] * prefSlice[i-1]
        suffSlice[n-1-i] = nums[n-i] * suffSlice[n-i]
    }

    for i := 0; i < n; i++ {
        output[i] = prefSlice[i] * suffSlice[i]
    }

    return output
}