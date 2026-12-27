func validPalindrome(s string) bool {
	isPalindrome:= func (s string, start, last int) bool {
		for start < last {
			if s[start] != s[last] {
				return false
			} 
			start ++
			last --
		}
		return true
	}

	start:= 0
	last := len(s)-1
	for start < last {
			if s[start] != s[last] {
				return isPalindrome(s, start+1,last) || isPalindrome(s, start,last-1)
			}
			start ++
			last --
		}
		return true
}
