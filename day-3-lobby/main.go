package main

import "fmt"
import "bufio"
import "os"
import "strconv"

func main() {

	maxVoltage := 0

	file, err := os.Open("input.txt")
	if err != nil {
		fmt.Print(err)
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)

	for scanner.Scan() {
        bankVoltage, _ := strconv.Atoi(computeBankVoltage(scanner.Text()))
		maxVoltage += bankVoltage
    }

	fmt.Printf("Max = %d", maxVoltage)
}

func computeBankVoltage(bank string) string {
	highestBattery := 0
	highestBatteryIdx := 0
	secondHighestBattery := 0
	secondHighestBatteryIdx := 0

	for idx, battery := range bank {
		bat, _ := strconv.Atoi(string(battery))

		if bat > highestBattery {
			if highestBattery > secondHighestBattery {
				secondHighestBattery = highestBattery
				secondHighestBatteryIdx = highestBatteryIdx
			}
			highestBattery = bat
			highestBatteryIdx = idx
		} else if bat > secondHighestBattery {
			secondHighestBattery = bat
			secondHighestBatteryIdx = idx
		}
	}
	
	bankVoltage := strconv.Itoa(highestBattery) + strconv.Itoa(secondHighestBattery)
	fmt.Printf("%s \t  %s\n", bank, bankVoltage)
	
	return bankVoltage
}