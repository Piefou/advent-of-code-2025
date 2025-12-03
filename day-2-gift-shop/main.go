package main

import "fmt"
import "bufio"
import "os"
import "strconv"
import "strings"

func main() {

	file, err := os.Open("input.txt")
	if err != nil {
		fmt.Print(err)
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)

	for scanner.Scan() {
        getRanges(scanner.Text())
    }
}

func getRanges(rangesLine string) {
	sum := 0
	ranges := strings.Split(rangesLine, ",")

	for _, rangeIds := range ranges {
		fmt.Println(rangeIds)
		idx := strings.Split(rangeIds, "-")
		beginIdx, _ := strconv.Atoi(idx[0])
		endIdx, _ := strconv.Atoi(idx[1])
		for i := beginIdx; i <= endIdx; i++ {
			valid := isIdValid(strconv.Itoa(i))
			if !valid {
				fmt.Printf("%d : %t \n", i, valid)
				sum+= i
			}
		}
	}

	fmt.Printf("Sum = %d", sum)
}

func isIdValid(id string) bool {
	firstHalf := id[:len(id)/2]
	secondHalf := id[len(id)/2:len(id)]
	return(firstHalf != secondHalf)
}