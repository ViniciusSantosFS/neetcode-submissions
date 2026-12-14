/*

Run time O(n)
Memory O(n)
*/
func containsNearbyDuplicate(nums []int, k int) bool {
	hashMap := make(map[int]int)

	for i, num := range nums {
		if j, ok := hashMap[num]; ok {
			if math.Abs(float64(i) - float64(j)) <= float64(k) {
				return true
			}
		}
		hashMap[num] = i
	}

	return false
}
