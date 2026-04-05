package utils

import (
	"encoding/base64"
	"fmt"
	"log"
	"os"
)

func GetFileSize(path string) (string, error) {
	info, err := os.Stat(path)
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("%.3f MB", float64(info.Size())/(1024.0*1024.0)), nil
}

func GetFile(path string) ([]byte, error) {
	log.Println("Reading file: ", path)
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("error reading the file:%w", err)
	}
	log.Println("Finished reading file: ", path)
	return data, nil
}
func Base64File(path string) (string, error) {
	data, err := GetFile(path)
	if err != nil {
		return "", err
	}
	return base64.StdEncoding.EncodeToString(data), nil
}
