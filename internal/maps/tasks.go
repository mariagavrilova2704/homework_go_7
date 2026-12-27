// Package maps содержит упражнения на индексы и частоты.
package maps

import (
	"slices"
)

// Frequencies возвращает количество появлений каждого числа.
func Frequencies(values []int) map[int]int {
	// TODO: задача 03.1; контракт и подсказка — в docs/.
	counts := make(map[int]int)
	for _, value := range values {
		counts[value]++
	}
	return counts
}

// FirstIndex возвращает map из значения в индекс его первого появления.
func FirstIndex(values []int) map[int]int {
	// TODO: задача 03.2; контракт и подсказка — в docs/.
	counts := make(map[int]int)
	for i, value := range values {
		if _, ok := counts[value]; !ok {
			counts[value] = i
		}
	}
	return counts
}

// ContainsDuplicate сообщает, встречается ли число хотя бы дважды.
// Адаптация LeetCode 217: https://leetcode.com/problems/contains-duplicate/
func ContainsDuplicate(values []int) bool {
	// TODO: задача 03.3; контракт и подсказка — в docs/.
	counts := make(map[int]struct{})
	for _, value := range values {
		if _, ok := counts[value]; ok {
			return true
		}
		counts[value] = struct{}{}
	}
	return false
}

// TwoSum возвращает индексы двух разных элементов с суммой target.
// Адаптация LeetCode 1: https://leetcode.com/problems/two-sum/
func TwoSum(values []int, target int) ([2]int, bool) {
	// TODO: задача 03.4; контракт и подсказка — в docs/.
	counts := make(map[int]int)
	for i, value := range values {
		second := target - value
		if num, ok := counts[second]; ok {
			return [2]int{num, i}, true
		}
		counts[value] = i
	}
	return [2]int{}, false
}

// UniqueIntersection возвращает уникальные общие числа по возрастанию.
// Адаптация LeetCode 349: https://leetcode.com/problems/intersection-of-two-arrays/
func UniqueIntersection(first, second []int) []int {
	// TODO: задача 03.5; контракт и подсказка — в docs/.
	checkMap := make(map[int]struct{}, len(first))
	for _, firstValue := range first {
		checkMap[firstValue] = struct{}{}
	}
	resultMap := make(map[int]struct{}, len(second))

	for _, secondValue := range second {
		if _, ok := checkMap[secondValue]; ok {
			resultMap[secondValue] = struct{}{}
		}
	}
	result := make([]int, 0, len(resultMap))
	for key := range resultMap {
		result = append(result, key)
	}
	slices.Sort(result)
	return result
}
