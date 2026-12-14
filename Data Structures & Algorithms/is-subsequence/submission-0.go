/*
Run Time O(n)
space O(1)
*/
func isSubsequence(s string, t string) bool {
	if (len(s) > len(t)) {
		return false
	}

	sPointer := 0 
	for i := range t {
		if sPointer >= len(s) {
			return true
		}
		if s[sPointer] == t[i] {
			sPointer++
		}
	}
	if sPointer >= len(s) {
		return true
	}
	return false
}
