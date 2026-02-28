package main

import (
	"archive/zip"
	"fmt"
	"io"
	"os"
)

func main() {
	if len(os.Args) < 3 {
		fmt.Println("Usage: go run tools/zip.go <binary_path> <zip_output_path>")
		os.Exit(1)
	}

	binaryPath := os.Args[1]
	zipPath := os.Args[2]

	err := zipFile(binaryPath, zipPath)
	if err != nil {
		fmt.Printf("Error creating zip: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("Successfully created %s from %s with executable permissions.\n", zipPath, binaryPath)
}

func zipFile(source, target string) error {
	zipFile, err := os.Create(target)
	if err != nil {
		return err
	}
	defer zipFile.Close()

	archive := zip.NewWriter(zipFile)
	defer archive.Close()

	info, err := os.Stat(source)
	if err != nil {
		return err
	}

	header, err := zip.FileInfoHeader(info)
	if err != nil {
		return err
	}

	// Important: Set the name to "bootstrap" as required by custom runtimes
	// or use the source filename. Since source might be "bootstrap.exe" or similar,
	// we enforce "bootstrap" as the name inside the zip for Lambda compliance if desired,
	// but here we just trust the input is named correctly or simply rename it.
	// For provided.al2023, the file inside zip MUST be named "bootstrap".
	header.Name = "bootstrap"
	header.Method = zip.Deflate

	// Set permissions to 0755 (rwxr-xr-x) explicitly for Linux compatibility
	// This is key for Windows builds!
	header.SetMode(0755)

	writer, err := archive.CreateHeader(header)
	if err != nil {
		return err
	}

	file, err := os.Open(source)
	if err != nil {
		return err
	}
	defer file.Close()

	_, err = io.Copy(writer, file)
	return err
}
