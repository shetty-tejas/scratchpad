package main

import (
	"bufio"
	"fmt"
	"os"
)

func main() {
	fmt.Println("BrainF*ck Interpreter")
	fmt.Println("Version 0.0.1")

	reader := bufio.NewReader(os.Stdin)
	for {
		fmt.Print("> ")

		program, err := reader.ReadString('\n')
		if err != nil {
			fmt.Println("could not read the standard input. error: ", err)
			continue
		}

		if program == "exit\n" {
			break
		}

		interpret(program)
		fmt.Println()
	}
}

func interpret(program string) {
	tape := [255]byte{}

	var ptr, pc int

	reader := bufio.NewReader(os.Stdin)
	for pc < len(program) {
		switch program[pc] {
		case '+':
			tape[ptr]++
		case '-':
			tape[ptr]--
		case '>':
			if ptr < len(tape) {
				ptr++
			}
		case '<':
			if ptr > 0 {
				ptr--
			}
		case '.':
			fmt.Printf("%c", tape[ptr])
		case ',':
			b, err := reader.ReadByte()
			if err != nil {
				_ = fmt.Errorf("something went wrong while reading. exiting. error: %s", err)
				return
			}

			tape[ptr] = b
		case '[':
			if tape[ptr] == 0 {
				for pc < len(program) {
					if program[pc] == ']' {
						break
					}

					pc++
				}
			}
		case ']':
			if tape[ptr] != 0 {
				for pc > 0 {
					if program[pc] == '[' {
						pc--
						break
					}

					pc--
				}
			}
		}

		pc++
	}
}
