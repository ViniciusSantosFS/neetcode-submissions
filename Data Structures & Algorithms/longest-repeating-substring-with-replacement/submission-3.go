/*

*/

func characterReplacement(s string, k int) int {
	count := make(map[byte]int)
	var mostFreq byte
	res := 0
	l := 0

	for r := range s {
		count[s[r]]++
		if count[s[r]] >= count[mostFreq] {
			mostFreq = s[r]
		}
		for r - l + 1 - count[mostFreq] > k {
			count[s[l]]--
			l++
			if count[s[r]] >= count[mostFreq] {
				mostFreq = s[r]
			}
		}
		res = max(res, r - l + 1)
	}
	return res
}
