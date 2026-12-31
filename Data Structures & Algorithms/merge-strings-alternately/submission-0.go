func mergeAlternately(word1 string, word2 string) string {
	r1, r2 := []rune(word1), []rune(word2)
	m, n := len(r1), len(r2)

	i, j := 0, 0
	result := ""

	// Use '=' instead of ':=' so i and j update the outer variables
	for ; i < m && j < n; i, j = i+1, j+1 {
		result += string(r1[i])
		result += string(r2[j])
	}
	for i < m {
		result += string(r1[i])
		i++
	}
	for j < n {
		result += string(r2[j])
		j++
	}
	return result
}

