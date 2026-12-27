func reverseString(s []byte) {
	for a, b := 0, len(s)- 1; a < b; a, b = a+1, b - 1 {
		x:=s[a]
		s[a] = s[b]
		s[b]=x
	}
}
