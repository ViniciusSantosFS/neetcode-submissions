/*
Run time O(n)
Space O(n + m)
*/
func wordPattern(pattern string, s string) bool {
	pMap := make(map[byte]string)
	sMap := make(map[string]byte)
	sArray := strings.Split(s, " ")

	if (len(sArray) != len(pattern)) {
		return false
	}

	for i, word := range sArray {
		if _, ok := sMap[word]; ok {
			if pMap[pattern[i]] != word {
				return false
			}
		}
		if _, ok := pMap[pattern[i]]; ok {
			if sMap[word] != pattern[i] {
				return false
			}
		}
		sMap[word] = pattern[i]
		pMap[pattern[i]] = word
	}

    return true
}