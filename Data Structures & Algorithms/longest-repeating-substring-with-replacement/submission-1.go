/*


Run time O(n)
Memory O(n)
*/

func characterReplacement(s string, k int) int {
	longest := 0
	hashMap := make(map[rune]int)
	var moreFreqChar rune
	windowSize := 0
	
	for right, char := range s {
		rightChar := rune(char)
		hashMap[rightChar]++
		if hashMap[rightChar] >= hashMap[moreFreqChar] {
			moreFreqChar = rightChar
		}
		windowSize++
		for windowSize - hashMap[moreFreqChar] > k {
			left := rune(s[right - windowSize + 1])
			hashMap[left]--
			if hashMap[left] < 0 {
				delete(hashMap, left)
			}
			if hashMap[rightChar] >= hashMap[moreFreqChar] {
				moreFreqChar = rightChar
			}
			windowSize--
		}

		longest = max(longest, windowSize)
	}
	return longest
}
