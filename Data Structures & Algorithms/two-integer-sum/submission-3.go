/*
Run time O(n)
Space O(n)
*/
func twoSum(nums []int, target int) []int {
	hashMap := make(map[int]int)
	
	for i, num := range nums {
		if j, ok := hashMap[target - num]; ok {
			return []int{j, i}
		}
		hashMap[num] = i
	}
	return []int{}
}
