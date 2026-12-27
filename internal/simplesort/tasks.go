// Package simplesort содержит упражнения на базовые сортировки.
package simplesort

// BubbleSort сортирует values по возрастанию обменом соседних элементов.
func BubbleSort(values []int) {
	// TODO: задача 05.1; контракт и подсказка — в docs/.
	for end := len(values) - 1; end > 0; end-- {
		swapped := false
		for i := 0; i < end; i++ {
			if values[i] > values[i+1] {
				values[i], values[i+1] = values[i+1], values[i]
				swapped = true
			}
		}
		if !swapped {
			break
		}
	}
}

// SelectionSort сортирует values, выбирая минимум для каждой позиции.
func SelectionSort(values []int) {
	// TODO: задача 05.2; контракт и подсказка — в docs/.
	for pos := 0; pos < len(values)-1; pos++ {
		minimum := pos
		for j := pos + 1; j < len(values); j++ {
			if values[j] < values[minimum] {
				minimum = j
			}
		}
		if minimum != pos {
			values[pos], values[minimum] = values[minimum], values[pos]
		}
	}
}

// InsertionSort вставляет каждый следующий элемент в отсортированную левую часть.
func InsertionSort(values []int) {
	// TODO: задача 05.3; контракт и подсказка — в docs/.
	for i := 1; i < len(values); i++ {
		current := values[i]
		j := i - 1
		for j >= 0 && values[j] > current {
			values[j+1] = values[j]
			j--
		}
		values[j+1] = current
	}

}

// IsSorted сообщает, отсортирован ли срез по неубыванию.
func IsSorted(values []int) bool {
	// TODO: задача 05.4; контракт и подсказка — в docs/.
	for i := 0; i < len(values)-1; i++ {
		if values[i] > values[i+1] {
			return false
		}
	}
	return true
}

// SortColors сортирует срез, содержащий только 0, 1 и 2, за O(n) времени
// и O(1) дополнительной памяти.
// Адаптация LeetCode 75: https://leetcode.com/problems/sort-colors/
func SortColors(values []int) {
	// TODO: задача 05.5; контракт и подсказка — в docs/.
	var count [3]int
	for _, v := range values {
		count[v]++
	}

	i := 0
	for color := 0; color < 3; color++ {
		for k := 0; k < count[color]; k++ {
			values[i] = color
			i++
		}
	}
}
