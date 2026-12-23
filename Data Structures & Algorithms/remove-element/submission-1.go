/*
Run time O(n)
Space O(1)
*/

func removeElement(nums []int, val int) int {
	k := 0
	l := 0
	r := len(nums) -1

	for l <= r {
		for l < r && nums[l] != val {
			k++
			l++
		}

		for l < r && nums[r] == val {
			r--
		}
		if nums[r] != val {
			k++
		}
		nums[l],nums[r] = nums[r],nums[l]
		l++
		r--
	}

	return k
}
