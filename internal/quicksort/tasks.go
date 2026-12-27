// Package quicksort содержит упражнения на разбиение и рекурсию.
package quicksort

// Partition разносит значения вокруг элемента values[right] и возвращает его
// окончательный индекс. Все значения слева должны быть меньше pivot, справа —
// больше или равны ему.
func Partition(values []int, left, right int) int {
	// TODO: задача 06.1; контракт и подсказка — в docs/.
	pivot := values[right]
	i := left
	for j := left; j < right; j++ {
		if values[j] < pivot {
			values[i], values[j] = values[j], values[i]
			i++
		}
	}
	values[i], values[right] = values[right], values[i]
	return i
}

// QuickSort сортирует values по возрастанию на месте.
func QuickSort(values []int) {
	// TODO: задача 06.2; контракт и подсказка — в docs/.
	quickSort(values, 0, len(values)-1)
}

func quickSort(values []int, left, right int) {
	if left >= right {
		return
	}
	p := Partition(values, left, right)
	quickSort(values, left, p-1)
	quickSort(values, p+1, right)
}

// QuickSortDescending сортирует values по убыванию на месте.
func QuickSortDescending(values []int) {
	// TODO: задача 06.3; контракт и подсказка — в docs/.
	quickSortDescending(values, 0, len(values)-1)

}

func PartitionDescending(values []int, left, right int) int {
	// TODO: задача 06.1; контракт и подсказка — в docs/.
	pivot := values[right]
	i := left
	for j := left; j < right; j++ {
		if values[j] >= pivot {
			values[i], values[j] = values[j], values[i]
			i++
		}
	}
	values[i], values[right] = values[right], values[i]
	return i
}

func quickSortDescending(values []int, left, right int) {
	if left >= right {
		return
	}
	p := PartitionDescending(values, left, right)
	quickSortDescending(values, left, p-1)
	quickSortDescending(values, p+1, right)
}

// QuickSortCopy возвращает отсортированную копию и не меняет входной срез.
func QuickSortCopy(values []int) []int {
	// TODO: задача 06.4; контракт и подсказка — в docs/.
	result := make([]int, len(values))
	for i, v := range values {
		result[i] = v
	}
	quickSort(result, 0, len(result)-1)
	return result
}

// SortArray возвращает values, отсортированный без библиотечной сортировки.
// Адаптация LeetCode 912: https://leetcode.com/problems/sort-an-array/
func SortArray(values []int) []int {
	buffer := make([]int, len(values))
	var sortRange func(left, right int)
	sortRange = func(left, right int) {
		if right-left < 2 {
			return
		}
		mid := left + (right-left)/2
		sortRange(left, mid)
		sortRange(mid, right)
		merge(values, left, mid, right, buffer)
		copy(values[left:right], buffer[left:right])
	}
	sortRange(0, len(values))
	return values
}

func merge(values []int, left, mid, right int, buffer []int) {
	i, j, k := left, mid, left
	for i < mid && j < right {
		if values[i] <= values[j] {
			buffer[k] = values[i]
			i++
		} else {
			buffer[k] = values[j]
			j++
		}
		k++
	}
	for i < mid {
		buffer[k] = values[i]
		i++
		k++
	}
	for j < right {
		buffer[k] = values[j]
		j++
		k++
	}
}
