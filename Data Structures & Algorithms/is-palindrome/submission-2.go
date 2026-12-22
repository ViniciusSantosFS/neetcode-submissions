/*
Run time O(n)
Space O(1)
*/
func isPalindrome(s string) bool {
	l := 0
	r := len(s) -1

	for l < r {
		for !isAlpha(toLower(s[l])) && l < r {
			l++
		}

		for !isAlpha(toLower(s[r])) && l < r {
			r--
		}

		if toLower(s[l]) != toLower(s[r]) {
			return false
		}
		l++
		r--
	}
	return true
}

func toLower(b byte) rune {
	return unicode.ToLower(rune(b))
}

func isAlpha(r rune) bool {
	return unicode.IsLetter(r) || unicode.IsDigit(r)
}
