func merge(nums1 []int, m int, nums2 []int, n int) {
	i, j, w := m -1, n-1, m + n - 1
	for ;w >= 0 && i >=0 && j >= 0; w = w-1 {
		if nums1[i] > nums2[j] {
			nums1[w] = nums1[i]
			nums1[i] = -1
			i--
		} else {
			nums1[w] = nums2[j]
			j--
		}
	}
	for ;j >=0; j, w = j - 1, w -1 {
		nums1[w] = nums2[j]
	}
}
