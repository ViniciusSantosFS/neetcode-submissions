/*
Run time O(n)
Space O(n)
*/

func isAnagram(s string, t string) bool {
	tMap := make(map[byte]int)
	sMap := make(map[byte]int)

	if len(s) != len(t) {
		return false
	}
	for i := range s {
		tMap[t[i]]++
		sMap[s[i]]++
	}

	if len(sMap) != len(tMap) {
		return false
	}

	for i := range s {
		if val, ok := tMap[s[i]]; ok {
			if val != sMap[s[i]] {
				return false
			}
		} else {
			return false
		}
	}
	return true
}
