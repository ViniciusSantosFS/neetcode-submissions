/*

*/
func maxArea(heights []int) int {
	maxStore := 0
	left := 0
	right := len(heights) -1

	for left < right {
		w := right - left
		a := w * min(heights[right], heights[left])
		maxStore = max(maxStore, a)
		if heights[left] < heights[right] {
			left++
		} else {
			right--
		}
	}

	return maxStore
}
