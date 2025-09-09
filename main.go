package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
	"strconv"
)

type instruction struct {
	lineNumber int
	command    string
	parameters []string
}

type variable struct {
	nombre string
	tipo   string
	valor  int
}

var listOfInstructions []instruction = []instruction{}

// Check errors during the file lecture
func checkError(e error) {
	if e != nil {
		fmt.Println("Error: ", e)
		panic(e)
	}
}

func convertInstructionToStruct(instructionString string){

	partsOfInstruction := strings.Fields(instructionString) //split the line by spaces
	lineNumberTemporal, err := strconv.Atoi(partsOfInstruction[0])
	checkError(err)

	structOfInstruction := instruction{
		lineNumber: lineNumberTemporal,
		command:    partsOfInstruction[1],
		parameters: partsOfInstruction[2:],
	}

	appendInstructionToSlice(structOfInstruction)
}

// Method to append an instruction to the listOfInstructions
func appendInstructionToSlice(newInstruction instruction) {
	
	listOfInstructions = append(listOfInstructions, newInstruction)
}

func chargeInstructions() {

	fileName := "instructions.txt"
	data, error := os.Open(fileName)

	checkError(error)

	scanner := bufio.NewScanner(data)

	// numberOfLine := 0
	for scanner.Scan() {
		temporalInstruction := scanner.Text()                     //get the line as an string
		
		convertInstructionToStruct(temporalInstruction)
		// fmt.Printf("Línea %d: %s\n", numberOfLine, temporalInstruction)
		// numberOfLine++
	}

}

func main() {
	chargeInstructions()
	fmt.Println(listOfInstructions)
}
