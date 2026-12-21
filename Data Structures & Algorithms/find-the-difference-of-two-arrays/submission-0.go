/*
Run time O(n)
Space O(n)
*/
func findDifference(nums1 []int, nums2 []int) [][]int {
	 res1 := []int{}
	 res2 := []int{}

	 setNums1 := make(map[int]bool)
	 setNums2 := make(map[int]bool)

	 for _, num := range nums1 {
		setNums1[num] = true
	 }
	 for _, num := range nums2 {
		setNums2[num] = true
	 }

	 for k := range setNums1 {
		if !setNums2[k] {
			res1 = append(res1, k)
		}
	 }
	
	 for k := range setNums2 {
		if !setNums1[k] {
			res2 = append(res2, k)
		}
	 }

	 return [][]int{res1, res2}
}
