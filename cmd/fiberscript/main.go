/***************************************************
* FiberScript - A new web language language with
* a new rendering engine.
*
* Copyright (c) 2026-present FiberScript authors.
* Licensed under the Apache License, Version 2.0.
* See the LICENSE file for details.
*
* Issues: <https://github.com/Fiberscript/fiberscript.git/issues>
***************************************************/

package main

import (
	"fmt"
	"os"
	"path/filepath"

	"fiberscript/src/lexer"
	"fiberscript/src/parser"
)

func main() {

	args := os.Args[1:]

	if len(args) > 0 && filepath.IsAbs(args[0]) {
		args = args[1:]
	}

	if len(args) == 0 {
		fmt.Println("Usage: fiber help")
		return
	}

	switch args[0] {
	case "help":
		fmt.Println("Commands: help, version, run <file>")

	case "version":
		fmt.Println("v0.1.0")

	case "run":
		if len(args) < 2 {
			fmt.Println("Usage: fiber run test.fbs")
			os.Exit(1)
		}
		run(args[1])

	default:
		fmt.Printf("Unknown command: %q, try help\n", os.Args[1])
		os.Exit(1)
	}
}

func run(path string) {
	data, err := os.ReadFile(path)
	if err != nil {
		fmt.Println("Error:", err)
		os.Exit(1)
	}

	program, err := parser.ParseProgram(lexer.New(string(data)))
	if err != nil {
		fmt.Println("Error:", err)
		os.Exit(1)
	}

	vars := map[string]string{}
	for _, s := range program {
		if s.Kind == "let" {
			vars[s.Name] = s.Value
			continue
		}
		value, ok := vars[s.Name]
		if !ok {
			fmt.Println("Error:", s.Name)
			os.Exit(1)
		}
		fmt.Println(value)
	}
}

func help() {
	fmt.Println(``)
}
