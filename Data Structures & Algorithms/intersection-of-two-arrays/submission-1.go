/*
Run time O(n + m)
Space O(n)
*/

func intersection(nums1 []int, nums2 []int) []int {
	set := buildSet(nums1)
	res := []int{}

	for _, num := range nums2 {
		if set[num] {
			res = append(res, num)
			delete(set, num)
		}
	}
	return res
}


func buildSet(nums []int) map[int]bool {
	set := make(map[int]bool)
	for _, num := range nums {
		set[num] = true
	}
	return set
}