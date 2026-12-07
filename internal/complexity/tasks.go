// Package complexity содержит первые упражнения на подсчёт операций.
package complexity

// MiddleElement возвращает средний элемент и true.
// Для пустого среза возвращает 0, false. При чётной длине берём правый из двух
// центральных элементов: индекс len(values)/2.
func MiddleElement(values []int) (int, bool) {
	// TODO: задача 01.1; контракт и подсказка — в docs/.
	if len(values) == 0 {
		return 0, false
	}
	return values[len(values)/2], true
}

// Sum возвращает сумму всех элементов.
func Sum(values []int) int {
	// TODO: задача 01.2; контракт и подсказка — в docs/.
	sum := 0
	for _, value := range values {
		sum += value
	}
	return sum
}

// CountEven возвращает количество чётных элементов.
func CountEven(values []int) int {
	// TODO: задача 01.3; контракт и подсказка — в docs/.
	count := 0
	for _, value := range values {
		if value%2 == 0 {
			count++
		}
	}
	return count
}

// PairCount возвращает число уникальных пар индексов i < j.
func PairCount(values []int) int {
	// TODO: задача 01.4; контракт и подсказка — в docs/.
	count := 0

	for i := 0; i < len(values)-1; i++ {
		for j := i + 1; j < len(values); j++ {
			count++
		}
	}
	return count
}

// HalvingSteps возвращает число делений n примерно пополам до значения <= 1.
func HalvingSteps(n int) int {
	// TODO: задача 01.5; контракт и подсказка — в docs/.
	if n <= 0 {
		return 0
	}
	count := 0
	for n > 1 {
		n = n/2 + n%2
		count++
	}
	return count
}
