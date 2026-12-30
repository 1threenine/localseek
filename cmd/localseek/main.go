package main

import (
	"bufio"
	"fmt"
	"os"

	"github.com/1threenine/localseek/internal/llm"
)

func main() {
	m := llm.New(os.Args[1], os.Args[2])
	fmt.Println("Starting llama-server...")
	if err := m.Start(); err != nil {
		fmt.Println("Error:", err)
		os.Exit(1)
	}
	defer m.Stop()
	fmt.Println("✅ Ready! Chat away (Ctrl+C to quit)\n")

	var history []llm.Message
	scanner := bufio.NewScanner(os.Stdin)

	for {
		fmt.Print("you: ")
		if !scanner.Scan() {
			break
		}
		input := scanner.Text()
		if input == "" {
			continue
		}

		history = append(history, llm.Message{Role: "user", Content: input})
		fmt.Print("llm: ")

		reply, err := m.Chat(history)
		if err != nil {
			fmt.Println("Error:", err)
			history = history[:len(history)-1]
			continue
		}

		history = append(history, llm.Message{Role: "assistant", Content: reply})
		fmt.Println()
	}
}
