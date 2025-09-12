package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

type instruction struct {
	command    string
	parameters []any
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

func parameterToInt(parameter string) int {
	value, err := strconv.Atoi(parameter)
	checkError(err)
	return value
}

func parameterToString(parameter string) string {
	return strings.Trim(parameter, "'") //Remove single quotes
}

func parameterToChar(parameter string) rune {
	temporalChar := rune(parameter[1])
	return temporalChar
}

func parameterToBool(parameter string) bool {
	if parameter == "TRUE" {
		return true
	}
	return false
}

func parameterToFloat(parameter string) float64 {
	value, err := strconv.ParseFloat(parameter, 64)
	checkError(err)
	return value
}

func splitListElements(s string) []string {
	elements := []string{}
	start := 0
	depth := 0

	for i, ch := range s {
		switch ch {
		case '[':
			depth++
		case ']':
			depth--
		case ',':
			if depth == 0 {
				elements = append(elements, strings.TrimSpace(s[start:i]))
				start = i + 1
			}
		}
	}

	// último elemento
	elements = append(elements, strings.TrimSpace(s[start:]))
	return elements
}

func parameterToList(parameter string) []any {
	listWithoutSquares := parameter[1 : len(parameter)-1]
	elementsOfList := splitListElements(listWithoutSquares)

	newList := []any{}
	for _, element := range elementsOfList {
		if strings.HasPrefix(element, "[") && strings.HasSuffix(element, "]") {
			newList = append(newList, parameterToList(element))
		} else {
			detectTypeOfParameter(&newList, element)
		}
	}

	return newList
}

func checkIfParameterIsList(parameter string) bool {
	if strings.HasPrefix(parameter, "[") && strings.HasSuffix(parameter, "]") {
		return true
	}
	return false
}

func detectTypeOfParameter(listOfParameters *[]any, parameter string) {

	parameter = strings.TrimSpace(parameter) // Remove leading and trailing spaces

	//int
	if _, err := strconv.Atoi(parameter); err == nil {
		temporalInt := parameterToInt(parameter)
		*listOfParameters = append(*listOfParameters, temporalInt)
		return
	}

	//char
	if strings.HasPrefix(parameter, "'") && strings.HasSuffix(parameter, "'") && len([]rune(parameter)) == 3 {
		temporalChar := parameterToChar(parameter)
		*listOfParameters = append(*listOfParameters, temporalChar)
		return
	}

	//string
	if strings.HasPrefix(parameter, "'") && strings.HasSuffix(parameter, "'") {
		temporalString := parameterToString(parameter)
		*listOfParameters = append(*listOfParameters, temporalString)
		return
	}

	//boolean
	parameter = strings.ToUpper(parameter)

	if parameter == "TRUE" || parameter == "FALSE" {
		temporalBool := parameterToBool(parameter)
		*listOfParameters = append(*listOfParameters, temporalBool)
		return
	}

	//float
	if _, err := strconv.ParseFloat(parameter, 64); err == nil {
		temporalFloat := parameterToFloat(parameter)
		*listOfParameters = append(*listOfParameters, temporalFloat)
		return
	}

}

func convertInstructionToStruct(instructionString string) {

	partsOfInstruction := strings.SplitN(instructionString, " ", 2) //split the line by spaces but just in two parts
	parametersOfInstruction := []any{}

	if len(partsOfInstruction) < 2 {
		parametersOfInstruction = nil
	} else{
		if checkIfParameterIsList(partsOfInstruction[1]) {
			parametersOfInstruction = append(parametersOfInstruction, parameterToList(partsOfInstruction[1]))
		} else {
			divisionOfParameters := strings.Split(partsOfInstruction[1], ",") // divide parameters by ","

			for _, param := range divisionOfParameters {
				detectTypeOfParameter(&parametersOfInstruction, param)
			}
		}
	}

	structOfInstruction := instruction{
		command:    partsOfInstruction[0],
		parameters: parametersOfInstruction,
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

	for scanner.Scan() {
		temporalInstruction := scanner.Text() //get the line as an string

		convertInstructionToStruct(temporalInstruction)
	}

}

func main() {
	chargeInstructions()
	for _, instr := range listOfInstructions {
		if len(instr.parameters) > 0 {
			fmt.Printf("Command: %s, Parameters: %v, Type: %T\n",
				instr.command,
				instr.parameters,
				instr.parameters[0])
		} else {
			fmt.Printf("Command: %s, Parameters: none\n", instr.command)
		}
	}
}
