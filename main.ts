/**
 * @author Marko Skorupan
 * @version 1.0.0
 * @date 2025-11-19
 * @fileoverview "Program to calculate total meal cost including tax and tip, and split  the bill between a number of people"
 */

//Set the variables
const mealCost: number = 315.99;
const numPeople: number = 5;

//Set rates
const HSTRate: number = 0.13
const tipRate: number = 0.15

//PROCESS
let taxAmount: number = mealCost * HSTRate
let tipAmount: number = mealCost * tipRate
let totalCost: number = mealCost + taxAmount + tipAmount
let costPerson: number = totalCost / numPeople

//OUTPUT
console.log("Subtotal: $",mealCost.toFixed(2))
console.log("Tax Amount: $",taxAmount.toFixed(2))
console.log("Tip Amount: $",tipAmount.toFixed(2))
console.log("Total Cost: $",totalCost.toFixed(2))
console.log("Cost Per Person: $",costPerson.toFixed(2))

//END
console.log("\nDone.")