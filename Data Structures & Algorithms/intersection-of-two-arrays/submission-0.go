/*
Run time O(n)
Space O(n)
*/

func intersection(nums1 []int, nums2 []int) []int {
    set1 := buildSet(nums1, make(map[int]bool))
	set2 := buildSet(nums2, make(map[int]bool))
	res := []int{}
	
	if len(set1) > len(set2) {
		for k := range set1 {
			if set2[k] {
				res = append(res, k)
			}
		}
	} else {
		for k := range set2 {
			if set1[k] {
				res = append(res, k)
			}
		}		
	}
	return res
}


func buildSet(nums []int, set map[int]bool) map[int]bool {
	for _, num := range nums {
		set[num] = true
	}
	return set
}