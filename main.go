/*
 * @author Marko Skorupan
 * @version 1.0.0
 * @date 2025-11-19
 * @fileoverview "Program to calculate total meal cost including tax and tip, and split the bill between a number of people"
 */

package main

import "fmt"

func main(){
// Constants
const HSTRate float64 = 0.13
const tipRate float64 = 0.15

//Variabes
var mealCost float64 = 315.99
var numPeople int = 5

//PROCESS
var taxAmount float64 = mealCost * HSTRate
var tipAmount float64 = mealCost * tipRate
var totalCost float64 = mealCost + taxAmount + tipAmount
var costPerson float64 = totalCost / float64(numPeople)

//OUTPUT
fmt.Println("Subtotal: $",mealCost)
fmt.Println("Tax Amount: $",taxAmount)
fmt.Println("Tip Amount: $",tipAmount)
fmt.Println("Total Cost: $",totalCost)
fmt.Println("Cost Per Personn: $",costPerson)

fmt.Println("\nDone")
}
