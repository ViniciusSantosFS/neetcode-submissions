/*
[""]
["bat","bag","bank","band"]


minLengthStr = bat
result := ""

for i := range len(minLengthStr) {
	char := minLengthStr[i]
	for j := range len(strs) {
		if char != strs[j][i] {
			return result
		}
	}
	result += char
}
return result

m = size of min str length
Run time O(n * m)

*/
func longestCommonPrefix(strs []string) string {
	minLengthStr := strs[0]
	for i := range strs {
		if len(strs[i]) < len(minLengthStr) {
			minLengthStr = strs[i]
		}
	}
	
	for i := range len(minLengthStr) {
		for _, str := range strs {
			if minLengthStr[i] != str[i] {
				return minLengthStr[:i]
			}
		}
	}

	return minLengthStr
}
