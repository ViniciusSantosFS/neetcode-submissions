/*
Run time O(n)
Space O(1)
*/
func findMaxConsecutiveOnes(nums []int) int {
	l := 0
	res := 0

	for r := range nums {
		if nums[r] != 1 {
			l = r
			l++
		} else {
			res = max(res, r - l + 1)
		}
	}
	return res
}
