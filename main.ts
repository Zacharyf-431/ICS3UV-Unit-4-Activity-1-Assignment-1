/**
 * @author: Zachary Fowler
 * @version: 1.0.0
 * @date: 2025-12-4
 * @fileoverview: calculates the average of given marks
 */

// assign variable
let sum: number = 0;

// INPUT
let numberOfMarks: number = Number(prompt("How many marks will you enter today?"));


// loop to read each mark
for (let markNum: number = 1; markNum <= numberOfMarks; markNum++) {
  let mark: number = Number(prompt("Enter mark " + markNum + ":"));
  
  // adds mark number to total
  sum = sum + mark; 
}

// calculate average
let average: number = sum / numberOfMarks;

// OUTPUT

console.log("You have entered " + numberOfMarks + " marks. The student's average is " + average + "%.");

if (average <= 49) {
  console.log("The student is failing.");
} else if (average <= 69) {
  console.log("The student's performance is just under average.");
} else if (average <= 79) {
  console.log("The student's performance is average.");
} else {
  console.log("The student is on the honour roll.");
}

console.log("\nDone.")