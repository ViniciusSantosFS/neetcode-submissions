/*
Run time O(n)
Space O(n)
*/
func canConstruct(ransomNote string, magazine string) bool {
	magazineMap := make(map[byte]int)

	if len(ransomNote) > len(magazine) {
		return false
	}
	for i := range magazine {
		magazineMap[magazine[i]]++
	}

	for i := range ransomNote {
		if freq, ok := magazineMap[ransomNote[i]]; ok {
			if freq == 0 {
				return false
			}
			magazineMap[ransomNote[i]]--
		} else {
			return false
		}
	}
	return true
}
