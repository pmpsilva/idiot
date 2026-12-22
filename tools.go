package main

import (
	"errors"
	"fmt"
	"strconv"
)

// maxGUIPasswordLength keeps a typo in the GUI from freezing the window.
const maxGUIPasswordLength = 1024

const digitChars = "0123456789"

// toolInput holds the values entered in the GUI for a tool.
type toolInput struct {
	text                     string
	letters, digits, special bool
}

// tool describes one GUI screen and the action behind it.
type tool struct {
	name        string
	description string
	inputLabel  string // empty when the tool takes no text input
	inputFilter string // characters accepted by the input; empty allows all
	defaultText string
	charOptions bool // show the password character-type checkboxes
	action      string
	run         func(toolInput) (string, error)
}

var tools = []tool{
	{
		name:        "UUID v4",
		description: "Generate a random UUID v4.",
		action:      "Generate",
		run:         func(toolInput) (string, error) { return generateUUID(), nil },
	},
	{
		name:        "ULID",
		description: "Generate a sortable unique identifier.",
		inputLabel:  "Prefix (optional)",
		action:      "Generate",
		run:         func(in toolInput) (string, error) { return generateULID(in.text), nil },
	},
	{
		name:        "Password",
		description: "Generate a cryptographically random password.",
		inputLabel:  "Length",
		inputFilter: digitChars,
		defaultText: "12",
		charOptions: true,
		action:      "Generate",
		run:         runPassword,
	},
	{
		name:        "Luhn: append",
		description: "Append a Luhn check digit to a number.",
		inputLabel:  "Number",
		inputFilter: digitChars,
		action:      "Append",
		run:         func(in toolInput) (string, error) { return appendLuhn(in.text) },
	},
	{
		name:        "Luhn: validate",
		description: "Validate the Luhn check digit of a number.",
		inputLabel:  "Number",
		inputFilter: digitChars,
		action:      "Validate",
		run:         func(in toolInput) (string, error) { return describeLuhn(in.text) },
	},
	{
		name:        "EID: generate",
		description: "Generate a test EID. Not a real, provisionable EID.",
		inputLabel:  "Leading digits (optional, default 89)",
		inputFilter: digitChars,
		action:      "Generate",
		run:         func(in toolInput) (string, error) { return generateEID(in.text) },
	},
	{
		name:        "EID: validate",
		description: "Validate a 32-digit EID (GSMA SGP.02).",
		inputLabel:  "EID",
		inputFilter: digitChars,
		action:      "Validate",
		run:         func(in toolInput) (string, error) { return describeEID(in.text), nil },
	},
	{
		name:        "IMSI swap",
		description: "Nibble-swap a 15-digit IMSI, or reverse an 18-digit swapped one.",
		inputLabel:  "IMSI",
		inputFilter: digitChars,
		action:      "Swap",
		run:         func(in toolInput) (string, error) { return swimsi(in.text) },
	},
}

func runPassword(in toolInput) (string, error) {
	length, err := strconv.Atoi(in.text)
	if err != nil {
		return "", errors.New("password length must be a number")
	}
	if length > maxGUIPasswordLength {
		return "", fmt.Errorf("password length must be at most %d", maxGUIPasswordLength)
	}
	return generatePassword(length, in.letters, in.digits, in.special)
}
