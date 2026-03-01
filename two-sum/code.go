package twosum

func twoSum(nums []int, target int) []int {
	exists := make(map[int]int)

	for i, num := range nums {
		complement := target - num

		if idx, ok := exists[complement]; ok {
			return []int{idx, i}
		}
		exists[num] = i
	}

	return nil
}
