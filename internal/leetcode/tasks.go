// Package leetcode содержит пять итоговых задач, пересказанных своими словами.
package leetcode

// BinarySearch704 возвращает индекс target в отсортированном срезе или -1.
// Оригинал: https://leetcode.com/problems/binary-search/
func BinarySearch704(values []int, target int) int {
	// TODO: задача 08.1; контракт и подсказка — в docs/.
	left, right := 0, len(values)

	for left < right {
		mid := left + (right-left)/2
		if values[mid] == target {
			return mid
		}
		if values[mid] < target {
			left = mid + 1
		} else {
			right = mid
		}
	}
	return -1
}

// RemoveDuplicates26 оставляет в начале отсортированного среза по одному
// экземпляру каждого значения и возвращает длину уникального префикса.
// Оригинал: https://leetcode.com/problems/remove-duplicates-from-sorted-array/
func RemoveDuplicates26(values []int) int {
	// TODO: задача 08.2; контракт и подсказка — в docs/.
	if len(values) == 0 {
		return 0
	}
	position := 1
	for i := 1; i < len(values); i++ {
		if values[i] != values[i-1] {
			values[position] = values[i]
			position++
		}
	}
	return position
}

// MoveZeroes283 переносит нули в конец, сохраняя порядок ненулевых значений.
// Оригинал: https://leetcode.com/problems/move-zeroes/
func MoveZeroes283(values []int) {
	// TODO: задача 08.3; контракт и подсказка — в docs/.
	position := 0
	for i := 0; i < len(values); i++ {
		if values[i] != 0 {
			values[position], values[i] = values[i], values[position]
			position++
		}
	}
}

// SortedSquares977 возвращает квадраты отсортированного среза в порядке
// возрастания за O(n) времени.
// Оригинал: https://leetcode.com/problems/squares-of-a-sorted-array/
func SortedSquares977(values []int) []int {
	// TODO: задача 08.4; контракт и подсказка — в docs/.
	n := len(values)
	result := make([]int, n)
	left, right := 0, n-1

	for k := n - 1; k >= 0; k-- {
		if Absolute(values[left]) > Absolute(values[right]) {
			result[k] = values[left] * values[left]
			left++
		} else {
			result[k] = values[right] * values[right]
			right--
		}
	}
	return result
}

func Absolute(x int) int {
	if x < 0 {
		return -x
	}
	return x
}

// MajorityElement169 возвращает значение, встречающееся больше len(values)/2 раз.
// Вход гарантированно содержит такой элемент.
// Оригинал: https://leetcode.com/problems/majority-element/
func MajorityElement169(values []int) int {
	// TODO: задача 08.5; контракт и подсказка — в docs/.
	result := make(map[int]int, len(values))
	for _, value := range values {
		result[value]++
	}
	for key, res := range result {
		if res > len(values)/2 {
			return key
		}
	}
	return -1
}
