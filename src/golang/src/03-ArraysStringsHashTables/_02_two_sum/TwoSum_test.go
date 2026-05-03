package twosum

import (
	"fmt"
	"testing"
)

func TestTwo(t *testing.T) {
	slice := []int{9, 2, 5, 6}

	result, err := TwoSum(slice, 7)

	if err != nil {
		t.Fatal(err.Error())
	}

	fmt.Println(result)

	if result[0] != 2 {
		t.Fatal("Se esperaba en result[0] el valor 2")
	}

	if result[1] != 1 {
		t.Fatal("Se esperaba en result[1] el valor 1")
	}

	if _, err := TwoSum(slice, 50); err == nil {
		t.Fatal("Se esperaba que fallara")
	}
}
