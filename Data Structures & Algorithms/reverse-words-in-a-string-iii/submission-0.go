/*
Run time O(n * m)
Space O(n)
*/
func reverseWords(s string) string {
	b := []byte(s)
	l := 0
	r := 0
	spaceIndex := 0

	for r <= len(b) {
		if r == len(b) || s[r] == ' ' {
			spaceIndex = r
			swap(b, l, r-1)
			r = spaceIndex + 1
			l = r
		} else {
			r++
		}
	}
	return string(b)
}

func swap(b []byte, l, r int) {
	for l < r {
		b[l],b[r] = b[r],b[l]
		l++
		r--
	}
}