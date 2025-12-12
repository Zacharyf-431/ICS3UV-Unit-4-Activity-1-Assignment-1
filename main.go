/*
	* Author: Zachary Fowler
	* Version: 1.0.0
	* Date: 2025-12-4
	* This file calculates the average of given marks
	*/

package main

import (
    "bufio"
    "fmt"
    "os"
    "strconv"
    "strings"
)

func main() {
		// create variables
		var sum = 0.0
    var reader = bufio.NewReader(os.Stdin)

    // promt for the number of marks
    fmt.Print("How many marks will you enter today? ")
    input, _ := reader.ReadString('\n')
    input = strings.TrimSpace(input)
    numberOfMarks, _ := strconv.Atoi(input) 



    // loop to get each mark
    for i := 1; i <= numberOfMarks; i++ {
        fmt.Printf("Enter mark %d: ", i)
        input, _ := reader.ReadString('\n')
        input = strings.TrimSpace(input)
        mark, _ := strconv.ParseFloat(input, 64) 
        sum += mark
    }
		// calculate average
    average := sum / float64(numberOfMarks)

		// OUTPUT
    fmt.Printf("You have entered %d marks. The student's average is %.2f%%.\n", numberOfMarks, average)
    if average <= 49 {
        fmt.Println("The student is failing.")
    } else if average <= 69 {
        fmt.Println("The student's performance is just under average.")
    } else if average <= 79 {
        fmt.Println("The student's performance is average.")
    } else {
        fmt.Println("The student is on the honour roll.")
    }
		fmt.Println("\nDone.")
}