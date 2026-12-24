/*
Run time O(n * m)
Space O(n)
*/
func firstUniqChar(s string) int {
	duplicatedMap := make(map[byte]bool)

	for i := range s {
		if _, ok := duplicatedMap[s[i]]; ok {
			duplicatedMap[s[i]] = true
		} else {
			duplicatedMap[s[i]] = false
		}
	}

	unique := []byte{}

	for k,v := range duplicatedMap {
		if !v {
			unique = append(unique, k)
		}
	}

	if len(unique) <= 0 {
		return -1
	}

	res := math.MaxInt
	for i := range s {
		if slices.Contains(unique, s[i]) {
			res = min(res, i)
		}
	}

	return res
}
