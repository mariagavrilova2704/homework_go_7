// Package analysis содержит упражнения, которые проверяют не только ответ,
// но и свойства алгоритма: число сравнений и сохранность входных данных.
package analysis

// SearchReport описывает результат поиска и число сравнений с элементами.
type SearchReport struct {
	Index       int
	Found       bool
	Comparisons int
}

// LinearWithSteps выполняет линейный поиск со счётчиком сравнений.
func LinearWithSteps(values []int, target int) SearchReport {
	// TODO: задача 07.1; контракт и подсказка — в docs/.
	count := 0
	for i, value := range values {
		count++
		if value == target {
			return SearchReport{
				Index:       i,
				Found:       true,
				Comparisons: count,
			}
		}
	}
	return SearchReport{
		Index:       -1,
		Found:       false,
		Comparisons: count,
	}
}

// BinaryWithSteps выполняет бинарный поиск со счётчиком сравнений.
func BinaryWithSteps(values []int, target int) SearchReport {
	// TODO: задача 07.2; контракт и подсказка — в docs/.
	count := 0
	left, right := 0, len(values)

	for left < right {
		mid := left + (right-left)/2
		count++
		if values[mid] == target {
			return SearchReport{
				Index:       mid,
				Found:       true,
				Comparisons: count,
			}
		}

		if values[mid] < target {
			left = mid + 1
		} else {
			right = mid
		}

	}

	return SearchReport{
		Index:       -1,
		Found:       false,
		Comparisons: count,
	}
}

// CountInversions считает пары i < j, для которых values[i] > values[j].
// Простое решение с двумя циклами имеет O(n²) времени и O(1) памяти.
func CountInversions(values []int) int {
	// TODO: задача 07.3; контракт и подсказка — в docs/.
	count := 0

	for i := 0; i < len(values); i++ {
		for j := i + 1; j < len(values); j++ {
			if values[i] > values[j] {
				count++
			}
		}
	}
	return count
}

// IsPermutation сообщает, содержат ли два среза одинаковые значения
// с одинаковым количеством повторов, независимо от порядка.
func IsPermutation(first, second []int) bool {
	// TODO: задача 07.4; контракт и подсказка — в docs/.
	if len(first) != len(second) {
		return false
	}

	f := make(map[int]int, len(first))
	s := make(map[int]int, len(second))

	for _, vF := range first {
		f[vF]++
	}
	for _, vS := range second {
		s[vS]++
	}

	for key, value := range f {
		if result, ok := s[key]; !ok || result != value {
			return false
		}
	}
	return true
}

// SortedCopy возвращает отсортированную копию и не меняет вход.
func SortedCopy(values []int) []int {
	// TODO: задача 07.5; контракт и подсказка — в docs/.

	newValues := make([]int, len(values))

	for k, value := range values {
		newValues[k] = value
	}

	for end := len(newValues) - 1; end > 0; end-- {
		swapped := false
		for i := 0; i < end; i++ {
			if newValues[i] > newValues[i+1] {
				newValues[i], newValues[i+1] = newValues[i+1], newValues[i]
				swapped = true
			}
		}
		if swapped == false {
			break
		}
	}
	return newValues
}
