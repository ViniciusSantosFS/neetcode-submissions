/*
Run time O(n)
Space O(n)
*/
func hasDuplicate(nums []int) bool {
	hashMap := make(map[int]bool)

	for _, num := range nums {
		if hashMap[num] {
			return true
		}
		hashMap[num] = true
	}
	return false
}
