/*
Run time O(n)
Space O(n)
*/
func findDisappearedNumbers(nums []int) []int {
	set := make(map[int]bool)
	res := []int{}

	for _, num := range nums {
		set[num] = true
	}

	for i := 1; i <= len(nums);i++ {
		if _, ok := set[i]; !ok {
			res = append(res, i)
		}
	}

	return res
}
