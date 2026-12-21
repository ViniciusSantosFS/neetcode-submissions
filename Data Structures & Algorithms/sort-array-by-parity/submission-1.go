/*
Run time O(n)
Space O(1)
*/
func sortArrayByParity(nums []int) []int {
	l := 0
	r := len(nums) -1

	for l < r {
		isLEven := nums[l] % 2 == 0
		isREven := nums[r] % 2 == 0

		switch {
			case isLEven && isREven || isLEven && !isREven:
				l++
			case !isLEven && !isREven || isLEven && !isREven:
				r--
			default:
				nums[l],nums[r] = nums[r],nums[l]
				l++
				r--
		}
	}
	return nums
}
