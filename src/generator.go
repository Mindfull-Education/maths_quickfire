package src

import (
	"fmt"
	"math/rand"
)

type OperationType int

const (
	Addition       OperationType = iota // 0
	Subtraction                         // 1
	Multiplication                      // 2
	Division                            // 3

	OperationCount
)

func PromptUser() {

	var n int
	for {
		fmt.Println("Enter the number of problems you wish to solve")
		fmt.Scan(&n)

		if n > 0 {
			break
		}

		fmt.Printf("Please enter a positive integer number of questions to solve \n")
	}

	if n == 1 {
		fmt.Printf("You will have %d problem to solve \n", n)
	} else {
		fmt.Printf("You will have %d problems to solve \n", n)
	}

	printQuestions(n)

}

func GenerateRandomMultiplicationQuestion() (int, int, int) {

	x := rand.Intn(15)
	y := rand.Intn(15)

	fmt.Printf("%d * %d = ", x, y)

	return x, y, int(Multiplication)

}

func GenerateRandomAdditionQuestion() (int, int, int) {

	x := rand.Intn(200)
	y := rand.Intn(200)

	fmt.Printf("%d + %d = ", x, y)

	return x, y, int(Addition)

}

func GenerateRandomSubtractionQuestion() (int, int, int) {

	x := rand.Intn(200)
	y := rand.Intn(200)

	fmt.Printf("%d - %d = ", x, y)

	return x, y, int(Subtraction)

}

func GenerateRandomDivisionQuestion() (int, int, int) {

	y := rand.Intn(14) + 1
	answer := rand.Intn(15)

	x := y * answer

	fmt.Printf("%d / %d = ", x, y)

	return x, y, int(Division)

}

func ChooseRandomGeneratorOperation() (int, int, int) {
	n := rand.Intn(4)
	switch n {
	case 0:

		return GenerateRandomAdditionQuestion()

	case 1:
		return GenerateRandomSubtractionQuestion()
	case 2:
		return GenerateRandomMultiplicationQuestion()
	case 3:
		return GenerateRandomDivisionQuestion()
	}
	return 0, 0, 0

}

func validateAnswer(x, y, n, answer int) bool {
	switch n {
	case 0:
		return x+y == answer
	case 1:
		return x-y == answer
	case 2:
		return x*y == answer
	case 3:
		return x/y == answer
	}
	return false
}

func printQuestions(n int) {
	correctCount := 0
	var isCorrect bool
	for i := 0; i < n; i++ {
		fmt.Printf("Q%d): ", i + 1)
		x, y, opCode := ChooseRandomGeneratorOperation()
		var userAnswer int
		fmt.Scan(&userAnswer)
		isCorrect = validateAnswer(x, y, opCode, userAnswer)

		if isCorrect {
			fmt.Println("Correct!")
			correctCount++
		} else {
			fmt.Println("Incorrect!")
		}

	}
	fmt.Printf("\nGame Over! You got %d out of %d questions correct!\n", correctCount, n)
}

