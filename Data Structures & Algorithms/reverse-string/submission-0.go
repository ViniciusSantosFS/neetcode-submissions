/*
Run time O(n)
Space O(1)
*/
func reverseString(s []byte) {
	l := 0
	r := len(s) -1

	for l < r {
		s[l],s[r] = s[r],s[l]
		l++
		r--
	}
}
