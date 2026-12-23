package main

import (
	"encoding/binary"
	"os"
)

// getUserName returns the Git username from GOGIT_USERNAME environment variable.
func getUserName() string {
	name := os.Getenv("GOGIT_USERNAME")
	if name == "" {
		panic("Username not set")
	}
	return name
}

// getPassword returns the Git password from GOGIT_PASSWORD environment variable.
func getPassword() string {
	pass := os.Getenv("GOGIT_PASSWORD")
	if pass == "" {
		panic("Password not set")
	}
	return pass
}

// getEmail returns the Git email from GOGIT_EMAIL environment variable.
func getEmail() string {
	email := os.Getenv("GOGIT_EMAIL")
	if email == "" {
		panic("Email not set")
	}
	return email
}

// paddInteger pads an integer to the given byte size using big-endian encoding.
func paddInteger(n int, size int) []byte {
	if size == 2 {
		b := make([]byte, size)
		binary.BigEndian.PutUint16(b, uint16(n))
		return b
	}

	b := make([]byte, size)
	binary.BigEndian.PutUint32(b, uint32(n))
	return b
}

// setCorrectMode normalizes the file mode to a valid Git mode (0x1ED or 0x1A4).
func setCorrectMode(mode int) int {
	const mask = 0x1FF // Mask to extract the last 9 bits
	const validMode1 = 0x1ED
	const validMode2 = 0x1A4
	mode = mode &^ mask
	return mode | validMode1
}
