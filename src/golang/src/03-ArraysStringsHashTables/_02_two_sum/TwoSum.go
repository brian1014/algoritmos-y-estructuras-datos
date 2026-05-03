package twosum

import (
	"errors"
)

func TwoSum(nums []int, target int) ([]int, error) {
	if len(nums) < 2 {
		return []int{}, errors.New("El array debe tener mas de dos datos")
	}

	compMap := map[int]int{}

	for index, value := range nums {
		if _, exists := compMap[value]; exists {
			return []int{index, compMap[value]}, nil
		}

		complement := target - value
		compMap[complement] = index
	}

	return []int{}, errors.New("No hay respuesta")
}
