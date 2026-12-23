/*
Run time O(n * m)
Space O(n)
*/
func countCharacters(words []string, chars string) int {
    charsMap := make(map[byte]int)
	shallow := make(map[byte]int)
	res := 0

	for i := range chars {
		charsMap[chars[i]]++
	}

	for _, word := range words {
		shallow = maps.Clone(charsMap)
		isGood := true

		for i := range word {
			if val, ok := shallow[word[i]]; ok {
				if val == 0 {
					isGood = false
					break
				}
				shallow[word[i]]--
			} else {
				isGood = false
				break				
			}
		}
		if isGood {
			res += len(word)
		}
	}
	return res
}