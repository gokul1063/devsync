package crypto

import (
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"os"
	"syscall"
	"fmt"
	"strings"

	"golang.org/x/term"
	"golang.org/x/crypto/chacha20poly1305"
	"golang.org/x/crypto/scrypt"
)

var sessionPassword string

type EncryptedData struct {
	Salt       string `json:"salt"`
	Nonce      string `json:"nonce"`
	Ciphertext string `json:"ciphertext"`
}

func SealEnv() {
	// 1. Check .env exists
	data, err := os.ReadFile(".env")
	if err != nil {
		fmt.Println(".env file not found")
		return
	}

	// 2. Read password
	password := getPasswordWithRetry(true)
	if password == "" {
		return
	}

	// 3. Generate salt
	salt := make([]byte, 16)
	rand.Read(salt)

	// 4. Derive key (32 bytes)
	key, err := scrypt.Key([]byte(password), salt, 1<<15, 8, 1, 32)
	if err != nil {
		fmt.Println("Key derivation failed")
		return
	}

	// 5. Create cipher
	aead, err := chacha20poly1305.New(key)
	if err != nil {
		fmt.Println("Cipher creation failed")
		return
	}

	// 6. Generate nonce
	nonce := make([]byte, aead.NonceSize())
	rand.Read(nonce)

	// 7. Encrypt
	ciphertext := aead.Seal(nil, nonce, data, nil)

	// 8. Encode to base64
	enc := EncryptedData{
		Salt:       base64.StdEncoding.EncodeToString(salt),
		Nonce:      base64.StdEncoding.EncodeToString(nonce),
		Ciphertext: base64.StdEncoding.EncodeToString(ciphertext),
	}

	// 9. Write to file
	file, err := os.Create(".devsync/env.enc")
	if err != nil {
		fmt.Println("Failed to write env.enc")
		return
	}
	defer file.Close()

	json.NewEncoder(file).Encode(enc)

	fmt.Println("Environment encrypted successfully")
}

func readPassword() string {
	bytePassword, err := term.ReadPassword(int(syscall.Stdin))
	fmt.Println()
	if err != nil {
		fmt.Println("Error reading password")
		return ""
	}
	return string(bytePassword)
}

func readPasswordConfirm() (string, bool) {
	fmt.Print("Enter password: ")
	p1 := readPassword()

	fmt.Print("Re-enter password: ")
	p2 := readPassword()

	if p1 == "" || p2 == "" {
		return "", false
	}

	if p1 != p2 {
		fmt.Println("Passwords do not match")
		return "", false
	}

	return p1, true
}


func UnsealEnv() {
	data, err := os.ReadFile(".devsync/env.enc")
	if err != nil {
		fmt.Println("No encrypted env found")
		return
	}

	var enc EncryptedData
	json.Unmarshal(data, &enc)

	// Decode base64
	salt, _ := base64.StdEncoding.DecodeString(enc.Salt)
	nonce, _ := base64.StdEncoding.DecodeString(enc.Nonce)
	ciphertext, _ := base64.StdEncoding.DecodeString(enc.Ciphertext)

	// Password
	password := getPasswordWithRetry(false)
	if password == "" {
		return
	}
	// Derive key
	key, err := scrypt.Key([]byte(password), salt, 1<<15, 8, 1, 32)
	if err != nil {
		fmt.Println("Key derivation failed")
		return
	}

	// Cipher
	aead, err := chacha20poly1305.New(key)
	if err != nil {
		fmt.Println("Cipher error")
		return
	}

	// Decrypt
	plaintext, err := aead.Open(nil, nonce, ciphertext, nil)
	if err != nil {
		fmt.Println("Decryption failed (wrong password?)")
		return
	}

	// Restore .env
	os.WriteFile(".env", plaintext, 0644)

	fmt.Println(".env restored successfully")
}

func getPasswordWithRetry(confirm bool) string {
	// ✅ reuse password if already entered
	if sessionPassword != "" {
		return sessionPassword
	}

	maxTries := 3

	for i := 0; i < maxTries; i++ {
		if confirm {
			pwd, ok := readPasswordConfirm()
			if ok {
				sessionPassword = pwd
				return pwd
			}
		} else {
			fmt.Print("Enter password: ")
			pwd := readPassword()
			if pwd != "" {
				sessionPassword = pwd
				return pwd
			}
		}

		fmt.Printf("Attempt %d/%d failed\n", i+1, maxTries)
	}

	fmt.Println("Max attempts reached")
	return ""
}


func encryptFile(inputPath, outputPath string) {
	data, err := os.ReadFile(inputPath)
	if err != nil {
		fmt.Println("File not found:", inputPath)
		return
	}

	password := getPasswordWithRetry(true)
	if password == "" {
		return
	}

	salt := make([]byte, 16)
	rand.Read(salt)

	key, err := scrypt.Key([]byte(password), salt, 1<<15, 8, 1, 32)
	if err != nil {
		fmt.Println("Key derivation failed")
		return
	}

	aead, err := chacha20poly1305.New(key)
	if err != nil {
		fmt.Println("Cipher creation failed")
		return
	}

	nonce := make([]byte, aead.NonceSize())
	rand.Read(nonce)

	ciphertext := aead.Seal(nil, nonce, data, nil)

	enc := EncryptedData{
		Salt:       base64.StdEncoding.EncodeToString(salt),
		Nonce:      base64.StdEncoding.EncodeToString(nonce),
		Ciphertext: base64.StdEncoding.EncodeToString(ciphertext),
	}

	file, err := os.Create(outputPath)
	if err != nil {
		fmt.Println("Failed to write:", outputPath)
		return
	}
	defer file.Close()

	json.NewEncoder(file).Encode(enc)

	// 🔥 DELETE original file AFTER encryption
	err = os.Remove(inputPath)
	if err != nil {
		fmt.Println("Warning: failed to delete original:", inputPath)
	}

	fmt.Println("Encrypted:", inputPath)
}


func decryptFile(inputPath, outputPath string) {
	data, err := os.ReadFile(inputPath)
	if err != nil {
		fmt.Println("Encrypted file not found:", inputPath)
		return
	}

	var enc EncryptedData
	json.Unmarshal(data, &enc)

	salt, _ := base64.StdEncoding.DecodeString(enc.Salt)
	nonce, _ := base64.StdEncoding.DecodeString(enc.Nonce)
	ciphertext, _ := base64.StdEncoding.DecodeString(enc.Ciphertext)

	password := getPasswordWithRetry(false)
	if password == "" {
		return
	}

	key, err := scrypt.Key([]byte(password), salt, 1<<15, 8, 1, 32)
	if err != nil {
		fmt.Println("Key derivation failed")
		return
	}

	aead, err := chacha20poly1305.New(key)
	if err != nil {
		fmt.Println("Cipher error")
		return
	}

	plaintext, err := aead.Open(nil, nonce, ciphertext, nil)
	if err != nil {
		fmt.Println("Decryption failed")
		return
	}

	err = os.WriteFile(outputPath, plaintext, 0644)
	if err != nil {
		fmt.Println("Failed to write:", outputPath)
		return
	}

	// 🔥 DELETE encrypted file after successful decrypt
	err = os.Remove(inputPath)
	if err != nil {
		fmt.Println("Warning: failed to delete encrypted file:", inputPath)
	}

	fmt.Println("Decrypted:", outputPath)
}


func SealAll() {
	files := map[string]string{
		".env":                         ".devsync/env.enc",
		".devsync/runtime.json":       ".devsync/runtime.enc",
		".devsync/bin-manifest.json":  ".devsync/bin-manifest.enc",
		".devsync/config.json":        ".devsync/config.enc",
		".devsync/meta.json":          ".devsync/meta.enc",
	}

	for in, out := range files {
		encryptFile(in, out)
	}
}

func UnsealAll() {
	files := map[string]string{
		".devsync/env.enc":            ".env",
		".devsync/runtime.enc":        ".devsync/runtime.json",
		".devsync/bin-manifest.enc":   ".devsync/bin-manifest.json",
		".devsync/config.enc":         ".devsync/config.json",
		".devsync/meta.enc":           ".devsync/meta.json",
	}

	for in, out := range files {
		decryptFile(in, out)
	}
}

func SealBins() {
	files, err := os.ReadDir(".devsync/bin")
	if err != nil {
		return
	}

	for _, f := range files {
		in := ".devsync/bin/" + f.Name()
		out := ".devsync/bin/" + f.Name() + ".enc"
		encryptFile(in, out)
	}
}

func UnsealBins() {
	files, err := os.ReadDir(".devsync/bin")
	if err != nil {
		return
	}

	for _, f := range files {
		if strings.HasSuffix(f.Name(), ".enc") {
			in := ".devsync/bin/" + f.Name()
			out := ".devsync/bin/" + strings.TrimSuffix(f.Name(), ".enc")
			decryptFile(in, out)
		}
	}
}


