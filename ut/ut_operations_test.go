package ut

import (
	"testing"
	"maths_quickfire/src"
)

type OperationType int

const (
	Addition       OperationType = iota // 0
	Subtraction                         // 1
	Multiplication                      // 2
	Division                            // 3
)

func TestChooseRandomOperationGenerator(t *testing.T) {
	_, _, chosen := src.ChooseRandomGeneratorOperation()
	if chosen < 0 || chosen >= int(src.OperationCount) {
		t.Errorf("[TestChooseRandomOperationGenerator] invalid operation type: %d", chosen)
	}

	t.Logf("[TestChooseRandomOperationGenerator] chosen operation type: %d", chosen)

}

func TestAdditionQuestion(t *testing.T) {
	_, _, addition := src.GenerateRandomAdditionQuestion()
	if addition != int(Addition) {
		t.Errorf(`[TestAdditionQuestion] want=%v, have=%v`, Addition, addition)
	}
}
func TestSubtractionQuestion(t *testing.T) {
	_, _, subtraction := src.GenerateRandomSubtractionQuestion()
	if subtraction != int(Subtraction) {
		t.Errorf(`[TestSubtractionQuestion] want=%v, have=%v`, Subtraction, subtraction)
	}
}
func TestMultiplicationQuestion(t *testing.T) {
	_, _, multiplication := src.GenerateRandomMultiplicationQuestion()
	if multiplication != int(Multiplication) {
		t.Errorf(`[TestMultiplicationQuestion] want=%v, have=%v`, Multiplication, multiplication)
	}
}
func TestDivisionQuestion(t *testing.T) {
	x, y, division := src.GenerateRandomDivisionQuestion()
	if division != int(Division) {
		t.Errorf(`[TestDivisionQuestion] want=%v, have=%v`, Division, division)
	}

	if y == 0 {
		t.Errorf(`[TestDivisionQuestion] division by 0 error, y=%d`, y)
	}

	// test uneven division
	if x % y != 0 {
		t.Errorf(`[TestDivisionQuestion] invalid: question should divide evenly`)
	}
}
