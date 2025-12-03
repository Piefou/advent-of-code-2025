package main

import "fmt"
import "bufio"
import "os"
import "strconv"

func main() {

	position := 50
	zeros := 0

	file, err := os.Open("input.txt")
	if err != nil {
		fmt.Print(err)
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)

	for scanner.Scan() {
        position = computeNextPosition(zeros, position, scanner.Text())
    }

	fmt.Print(position)
}

func computeNextPosition(zeros int, currentPosition int, command string) int {
	sign := string(command[0])
	increments, _ := strconv.Atoi(command[1:len(command)])

	if(sign == "L") {
		increments -= 2 * increments
	}

	currentPosition += increments

	fmt.Printf(command + "\t" + sign + "\t" + "%d" + "\n", increments)
	fmt.Printf("%d\n", currentPosition)
	return currentPosition
}