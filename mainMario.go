package main

import (
	"bufio"
	"fmt"
	"os"
	"reflect"
)

// ****************************** Parte Sebastián ******************************

type Variable struct {
	name    string
	varType string
	value   any
}

type ExecutableFunction func(params ...any)

var globalFunctions = map[string]ExecutableFunction{
	"print": func(params ...any) {
		fmt.Println(params...)
	},
}

var variables = map[string]any{
	"x":         10,
	"y":         20,
	"miListica": []int{3, 4, 5},
}

type Instruction struct {
	Op    string
	Param any
}

var instructionsList = []Instruction{
	{"LOAD_CONST", "0"},
	{"STORE_FAST", "x"},
	{"END", ""},
}

type Stack []any

var programStack Stack

// Push agrega un elemento a la pila
func (p *Stack) Push(v any) {
	*p = append(*p, v)
}

// Pop saca el último elemento de la pila y lo devuelve
func (p *Stack) Pop() any {
	if len(*p) == 0 {
		return nil // pila vacía
	}
	// Tomamos el último elemento
	index := len(*p) - 1
	elem := (*p)[index]
	// Reducimos la pila
	*p = (*p)[:index]
	return elem
}

// ****************************** Parte Sebastián ******************************
/*
func convertValues(argumentValue string) any {

}*/

func PopAndOperndsValidation(operand1, operand2 any) bool {
	if operand1 == nil || operand2 == nil {
		fmt.Println(string("\x1b[31m") + "Stack error!")
		fmt.Print("Invalid attempt to pop an element from the stack! Stack is empty." + string("\x1b[0m"))
		return true
	}
	if reflect.TypeOf(operand1) != reflect.TypeOf(operand2) {
		fmt.Println(string("\x1b[31m") + "Operand error!")
		fmt.Printf("Comparison between different operand types: %s != %s"+string("\x1b[0m"), reflect.TypeOf(operand1).String(), reflect.TypeOf(operand2).String())
		return true
	}
	return false
}

func ExecuteBinaryOperation(operator string) (bool, int) {
	operand2 := programStack.Pop()
	operand1 := programStack.Pop()
	fmt.Println(operand1, operand2)
	if PopAndOperndsValidation(operand1, operand2) {
		return true, -1
	}

	var operationResult any

	switch value1 := operand1.(type) {
	case int:
		value2 := operand2.(int)
		switch operator {
		case "+":
			operationResult = value1 + value2
			fmt.Println(operationResult)
		case "-":
			operationResult = value1 - value2
		case "*":
			operationResult = value1 * value2
		case "/":
			operationResult = value1 / value2
		case "%":
			operationResult = value1 % value2
		}
	case float64:
		value2 := operand2.(float64)
		switch operator {
		case "+":
			operationResult = value1 + value2
		case "-":
			operationResult = value1 - value2
		case "*":
			operationResult = value1 * value2
		case "/":
			operationResult = value1 / value2
		}
	case string:
		value2 := operand2.(string)
		switch operator {
		case "+":
			operationResult = value1 + value2
		default:
			fmt.Println(string("\x1b[31m") + "Operation error!")
			fmt.Printf("Operator %s not supported between strings."+string("\x1b[0m"), operator)
			return true, -1
		}
	case rune:
		value2 := operand2.(rune)
		switch operator {
		case "+":
			operationResult = value1 + value2
		default:
			fmt.Println(string("\x1b[31m") + "Operation error!")
			fmt.Printf("Operator %s not supported between rune (char)."+string("\x1b[0m"), operator)
			return true, -1
		}
	case bool:
		value2 := operand2.(bool)
		switch operator {
		case "&&":
			operationResult = value1 && value2
		case "||":
			operationResult = value1 || value2
		default:
			fmt.Println(string("\x1b[31m") + "Operation error!")
			fmt.Printf("Operator %s not supported between rune (char)."+string("\x1b[0m"), operator)
			return true, -1
		}
	default:
		fmt.Println(string("\x1b[31m") + "Operand error!")
		fmt.Printf("Type (%s) does not support +, -, * or /."+string("\x1b[0m"), reflect.TypeOf(operand1))
		return true, -1
	}
	programStack.Push(operationResult)
	return false, -1
}

func arraysValidation() (bool, []any, string, int) {
	index := programStack.Pop()
	arrayName := programStack.Pop()

	if index == nil || arrayName == nil {
		fmt.Println(string("\x1b[31m") + "Stack error!")
		fmt.Print("Invalid attempt to pop an element from the stack! Stack is empty." + string("\x1b[0m"))
		return true, nil, "", -1
	}
	if reflect.TypeOf(index) != reflect.TypeOf(0) || reflect.TypeOf(arrayName) != reflect.TypeOf("") {
		fmt.Println(string("\x1b[31m") + "Type error!")
		fmt.Printf("Elements expected [int, array || slice] but given [%s, %s]."+string("\x1b[0m"), reflect.TypeOf(index), reflect.TypeOf(arrayName))
		return true, nil, "", -1
	}
	destinityIndex := index.(int)
	arrayVariable := variables[arrayName.(string)]
	if arrayVariable == nil {
		fmt.Println(string("\x1b[31m") + "Variable error!")
		fmt.Printf("Variable name %s does not exist."+string("\x1b[0m"), variables[arrayName.(string)])
		return true, nil, "", -1
	}
	if reflect.TypeOf(arrayVariable).Kind() != reflect.Slice && reflect.TypeOf(arrayVariable).Kind() != reflect.Array {
		fmt.Println(string("\x1b[31m") + "Variable error!")
		fmt.Printf("The type [%s] of the element (array) [%s] found by the name [%s] is not an array or slice."+string("\x1b[0m"), reflect.TypeOf(arrayVariable), arrayVariable, arrayName)
		return true, nil, "", -1
	}
	array := arrayVariable.([]any)
	if destinityIndex > len(array)-1 {
		fmt.Println(string("\x1b[31m") + "Index error!")
		fmt.Printf("Invalid atempt to save a value in a non existing index of the array: %d (maximum is %d)\n"+string("\x1b[0m"), destinityIndex, len(array)-1)
		return true, nil, "", -1
	}
	return false, array, arrayName.(string), destinityIndex
}

// ****************************** Functions set ******************************

func LoadConst(constantArgumentValue any) (bool, int) {
	programStack.Push(constantArgumentValue)
	return false, -1
}

func LoadFast(variableName string) (bool, int) {
	fmt.Println(variableName)
	programStack.Push(variables[variableName])
	return false, -1
}

func StoreFast(variableName string) (bool, int) {
	variables[variableName] = programStack.Pop()
	return false, -1
}

func LoadGlobal(functionName string) (bool, int) {
	function, noErrors := globalFunctions[functionName]
	if !noErrors {
		fmt.Println(string("\x1b[31m") + "Command error!")
		fmt.Printf("Unrecognized Function: %s"+string("\x1b[0m")+".\n", functionName)
		return true, -1
	}
	programStack.Push(function)
	return false, -1
}

func CallFunction(numberOfParameters int) (bool, int) {
	functionReference := programStack.Pop()
	if functionReference == nil {
		fmt.Println(string("\x1b[31m") + "Stack error!")
		fmt.Print("Invalid attempt to pop an element from the stack! Stack is empty." + string("\x1b[0m"))
		return true, -1
	}
	parametersList := make([]any, numberOfParameters)
	for i := numberOfParameters - 1; i >= 0; i-- {
		element := programStack.Pop()
		if element == nil {
			fmt.Println(string("\x1b[31m") + "Stack error!")
			fmt.Printf("Invalid attempt to pop an element from the stack! There are no enough elements for creating a list of size %d."+string("\x1b[0m"), numberOfParameters)
			return true, -1
		}
		parametersList[i] = element
	}
	if functionName, ok := functionReference.(string); !ok {
		if functionA, exists := globalFunctions[functionName]; exists {
			functionA(parametersList...)
			return false, -1
		}
		fmt.Println(string("\x1b[31m") + "Function error!")
		fmt.Print("Invalid attempt to pop an element from the stack! Stack is empty." + string("\x1b[0m"))
		return true, -1
	}
	fmt.Println(string("\x1b[31m") + "Type error!")
	fmt.Printf("String expected for the functions's name, but %s given."+string("\x1b[0m"), reflect.TypeOf(functionReference))
	return true, -1
}

func CompareOp(operator string) (bool, int) {
	operand2 := programStack.Pop()
	operand1 := programStack.Pop()

	if PopAndOperndsValidation(operand1, operand2) {
		return true, -1
	}
	var comparisonResult bool

	switch value1 := operand1.(type) {
	case int:
		value2 := operand2.(int)
		switch operator {
		case "<":
			comparisonResult = value1 < value2
		case ">":
			comparisonResult = value1 > value2
		case "==":
			comparisonResult = value1 == value2
		case "!=":
			comparisonResult = value1 != value2
		case "<=":
			comparisonResult = value1 <= value2
		case ">=":
			comparisonResult = value1 >= value2
		default:
			fmt.Println(string("\x1b[31m") + "Operator error!")
			fmt.Printf("Operator %s is not defined for type(int)"+string("\x1b[0m"), operator)
			return true, -1
		}
	case float64:
		value2 := operand2.(float64)
		switch operator {
		case "<":
			comparisonResult = value1 < value2
		case ">":
			comparisonResult = value1 > value2
		case "==":
			comparisonResult = value1 == value2
		case "!=":
			comparisonResult = value1 != value2
		case "<=":
			comparisonResult = value1 <= value2
		case ">=":
			comparisonResult = value1 >= value2
		default:
			fmt.Println(string("\x1b[31m") + "Operator error!")
			fmt.Printf("Operator %s is not defined for type(float64)"+string("\x1b[0m"), operator)
			return true, -1
		}
	case string:
		value2 := operand2.(string)
		switch operator {
		case "<":
			comparisonResult = value1 < value2
		case ">":
			comparisonResult = value1 > value2
		case "==":
			comparisonResult = value1 == value2
		case "!=":
			comparisonResult = value1 != value2
		case "<=":
			comparisonResult = value1 <= value2
		case ">=":
			comparisonResult = value1 >= value2
		default:
			fmt.Println(string("\x1b[31m") + "Operator error!")
			fmt.Printf("Operator %s is not defined for type(string)"+string("\x1b[0m"), operator)
			return true, -1
		}
	case rune:
		value2 := operand2.(rune)
		switch operator {
		case "<":
			comparisonResult = value1 < value2
		case ">":
			comparisonResult = value1 > value2
		case "==":
			comparisonResult = value1 == value2
		case "!=":
			comparisonResult = value1 != value2
		case "<=":
			comparisonResult = value1 <= value2
		case ">=":
			comparisonResult = value1 >= value2
		default:
			fmt.Println(string("\x1b[31m") + "Operator error!")
			fmt.Printf("Operator %s is not defined for type(rune)"+string("\x1b[0m"), operator)
			return true, -1
		}
	case bool:
		value2 := operand2.(bool)
		switch operator {
		case "==":
			comparisonResult = value1 == value2
		case "!=":
			comparisonResult = value1 != value2
		default:
			fmt.Println(string("\x1b[31m") + "Operator error!")
			fmt.Printf("Operator %s is not defined for type(bool)"+string("\x1b[0m"), operator)
			return true, -1
		}
	default:
		fmt.Println(string("\x1b[31m") + "Operand error!")
		fmt.Print("Unrecognized operand type" + string("\x1b[0m"))
		return true, -1
	}
	programStack.Push(comparisonResult)
	return false, -1
}

func BinarySubstract() (bool, int) {
	return ExecuteBinaryOperation("-")
}

func BinaryAdd() (bool, int) {
	return ExecuteBinaryOperation("+")
}

func BinaryMultiply() (bool, int) {
	return ExecuteBinaryOperation("*")
}

func BinaryDivide() (bool, int) {
	return ExecuteBinaryOperation("/")
}

func BinaryAnd() (bool, int) {
	return ExecuteBinaryOperation("&&")
}

func BinaryOr() (bool, int) {
	return ExecuteBinaryOperation("||")
}

func BinaryModulo() (bool, int) {
	return ExecuteBinaryOperation("%")
}

func StoreSubscr() (bool, int) {
	noErrors, array, arrayName, destinityIndex := arraysValidation()

	if !noErrors {
		return true, -1
	}
	value := programStack.Pop()
	if value == nil {
		fmt.Println(string("\x1b[31m") + "Stack error!")
		fmt.Print("Invalid attempt to pop an element from the stack! Stack is empty." + string("\x1b[0m"))
		return true, -1
	}
	if reflect.TypeOf(value) != reflect.TypeOf(array).Elem() {
		fmt.Println(string("\x1b[31m") + "Variable error!")
		fmt.Printf("The type [%s] of the value [%s] given does not match the type of the elements of the array [%s]."+string("\x1b[0m"), reflect.TypeOf(value), value, reflect.TypeOf(array).Elem())
		return true, -1
	}
	array[destinityIndex] = value
	variables[arrayName] = array
	return false, -1
}

func BinarySubscr() (bool, int) {
	noErrors, array, _, destinityIndex := arraysValidation()

	if !noErrors {
		return true, -1
	}
	programStack.Push(array[destinityIndex])
	return false, -1
}

func JumpAbsolute(lineIndex int) (bool, int) {
	if lineIndex > len(instructionsList)-1 {
		fmt.Println(string("\x1b[31m") + "Index error!")
		fmt.Printf("Invalid atempt to jump at a non existing line: %d (maximum is %d\n"+string("\x1b[0m"), lineIndex, len(instructionsList)-1)
		return true, -1
	}
	return false, lineIndex
}

func JumpIfTrue(lineIndex int) (bool, int) {
	if lineIndex > len(instructionsList)-1 {
		fmt.Println(string("\x1b[31m") + "Index error!")
		fmt.Printf("Invalid atempt to jump at a non existing line: %d (maximum is %d\n"+string("\x1b[0m"), lineIndex, len(instructionsList)-1)
		return true, -1
	}
	boolResult := programStack.Pop()
	if boolResult == nil {
		fmt.Println(string("\x1b[31m") + "Stack error!")
		fmt.Print("Invalid attempt to pop an element from the stack! Stack is empty." + string("\x1b[0m"))
		return true, -1
	}
	if boolResult == true {
		return false, lineIndex
	}
	return false, -1
}

func JumpIfFalse(lineIndex int) (bool, int) {
	if lineIndex > len(instructionsList)-1 {
		fmt.Println(string("\x1b[31m") + "Index error!")
		fmt.Printf("Invalid atempt to jump at a non existing line: %d (maximum is %d\n"+string("\x1b[0m"), lineIndex, len(instructionsList)-1)
		return true, -1
	}
	boolResult := programStack.Pop()
	if boolResult == nil {
		fmt.Println(string("\x1b[31m") + "Stack error!")
		fmt.Print("Invalid attempt to pop an element from the stack! Stack is empty." + string("\x1b[0m"))
		return true, -1
	}
	if boolResult == false {
		return false, lineIndex
	}
	return false, -1
}

func BuildList(numberOfElements int) (bool, int) {
	elementsList := make([]any, numberOfElements)
	for i := numberOfElements - 1; i >= 0; i-- {
		element := programStack.Pop()
		if element == nil {
			fmt.Println(string("\x1b[31m") + "Stack error!")
			fmt.Printf("Invalid attempt to pop an element from the stack! There are no enough elements for creating a list of size %d."+string("\x1b[0m"), numberOfElements)
			return true, -1
		}
		elementsList[i] = element
	}
	programStack.Push(elementsList)
	return false, -1
}

func functionsSet(instruction Instruction) (bool, int) {
	//instructions := strings.Split(instruction, " ")
	instructionName := instruction.Op
	fmt.Println(instructionName, instruction.Param)
	switch instructionName {
	case "LOAD_CONST":
		return LoadConst(instruction.Param)
	case "LOAD_FAST":
		return LoadFast(instruction.Param)
	case "STORE_FAST":
		return StoreFast(instruction.Param)
	case "LOAD_GLOBAL":
		return LoadGlobal(instruction.Param)
	case "CALL_FUNCTION":
		return CallFunction(instruction.Param)
	case "COMPARE_OP":
		return CompareOp(instruction.Param)
	case "BINARY_SUBSTRACT":
		return BinarySubstract()
	case "BINARY_ADD":
		return BinaryAdd()
	case "BINARY_MULTIPLY":
		return BinaryMultiply()
	case "BINARY_DIVIDE":
		return BinaryDivide()
	case "BINARY_AND":
		return BinaryAnd()
	case "BINARY_OR":
		return BinaryOr()
	case "BINARY_MODULO":
		return BinaryModulo()
	case "STORE_SUBSCR":
		return StoreSubscr()
	case "BINARY_SUBSCR":
		return BinarySubscr()
	case "JUMP_ABSOLUTE":
		return JumpAbsolute(instruction.Param)
	case "JUMP_IF_TRUE":
		return JumpIfTrue(instruction.Param)
	case "JUMP_IF_FALSE":
		return JumpIfFalse(instruction.Param)
	case "BUILD_LIST":
		return BuildList(instruction.Param)
	case "END":
		return true, -1
	default:
		fmt.Println(string("\x1b[31m") + "Command error!")
		fmt.Printf("Unrecognized instruction: %s"+string("\x1b[0m")+"\n", instruction)
		return true, -1
	}
}

func buildREPLcommand(instructionCommand string) Instruction {
	var commandName string
	var commandArgs string
	characterIndex := 0
	commandLength := len(instructionCommand)
	for instructionCommand[characterIndex] != ' ' {
		commandName += string(instructionCommand[characterIndex])
		characterIndex++

		if characterIndex >= commandLength {
			return Instruction{Op: commandName, Param: ""}
		}
	}
	characterIndex++
	for characterIndex < commandLength {
		commandArgs += string(instructionCommand[characterIndex])
		characterIndex++
	}
	return Instruction{Op: commandName, Param: commandArgs}
}

func runREPL() {
	instruction := Instruction{}
	programError := false
	for instruction.Op != "END" && !programError {
		fmt.Print(">>> ")
		instructionCommand, _ := bufio.NewReader(os.Stdin).ReadString('\n')
		instructionCommand = instructionCommand[:len(instructionCommand)-1]
		instruction = buildREPLcommand(instructionCommand)
		programError, _ = functionsSet(instruction)
	}
}

func runFile() {
	instructionName := ""
	instruction := Instruction{}
	programError := false
	currentLineIndex := 0
	for instructionName != "END" && !programError {
		instruction = instructionsList[currentLineIndex]
		instructionName = instruction.Op
		i := -1
		programError, i = functionsSet(instruction)
		if i == -1 {
			currentLineIndex++
		} else {
			currentLineIndex = i
		}
	}
}

func main() {
	if len(os.Args) < 2 {
		fmt.Println("Ingrese parámetros")
		runREPL()
		return
	} else {
		argumentFileName := os.Args[1]
		fmt.Println("All good", argumentFileName)
		runFile()
	}
}
