
func topKFrequent(nums []int, k int) []int {
    m := make(map[int]int)
    result := make([]int, 0, k)


    for _, num := range nums {
        m[num]++
    }

    bucket := make([][]int, len(nums)+1)

    for num, freq := range m {
        bucket[freq] = append(bucket[freq], num)
    }

    for i := len(bucket) - 1; i > 0; i-- {
        for _, num := range bucket[i] {
            result = append(result, num)

            if len(result) == k {
                return result
            }
        }
    }

    return result
}
