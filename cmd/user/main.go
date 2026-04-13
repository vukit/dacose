package main

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"os"

	"golang.org/x/crypto/bcrypt"
	"golang.org/x/term"
)

type User struct {
	Username string `json:"username"`
	Password string `json:"password"`
	Topic    string `json:"topic"`
}

func main() {
	fmt.Print("Enter username: ")

	scanner := bufio.NewScanner(os.Stdin)
	scanner.Scan()
	username := scanner.Text()

	fmt.Print("Enter password: ")

	password, err := term.ReadPassword(0)
	if err != nil {
		fmt.Printf("%v", err)
		os.Exit(1)
	}

	cryptPassword, err := bcrypt.GenerateFromPassword(password, bcrypt.MinCost)
	if err != nil {
		fmt.Printf("%v", err)
		os.Exit(1)
	}

	user := User{
		Username: username,
		Password: string(cryptPassword),
		Topic:    username,
	}

	result := &bytes.Buffer{}
	encoder := json.NewEncoder(result)

	err = encoder.Encode(user)
	if err != nil {
		fmt.Printf("%v", err)
		os.Exit(1)
	}

	prettyResult := &bytes.Buffer{}

	err = json.Indent(prettyResult, result.Bytes(), "", "\t")
	if err != nil {
		fmt.Printf("%v", err)
		os.Exit(1)
	}

	fmt.Printf("\n\n%s\n", prettyResult)
}
