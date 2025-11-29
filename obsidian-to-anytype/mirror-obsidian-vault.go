package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

var excludedExtensions = map[string]bool{
	".png":           true,
	".jpg":           true,
	".jpeg":          true,
	".gif":           true,
	".bmp":           true,
	".svg":           true,
	".excalidraw.md": true, 
	".pdf":           true,
	".zip":           true,
}

func main() {
	srcPtr := flag.String("src", "", "Path to the original Obsidian Vault (Source)")
	dstPtr := flag.String("dst", "", "Path where the cleaned mirror will be created (Destination)")
	flag.Parse()

	if *srcPtr == "" || *dstPtr == "" {
		fmt.Println("❌ Error: You must provide both -src and -dst paths.")
		fmt.Println("Usage: go run mirror_vault.go -src \"/path/to/source\" -dst \"/path/to/destination\"")
		os.Exit(1)
	}

	fmt.Println("--- Obsidian Vault Mirror Tool ---")
	fmt.Printf("📂 Source:      %s\n", *srcPtr)
	fmt.Printf("📂 Destination: %s\n", *dstPtr)
	fmt.Println("----------------------------------")

	if err := os.MkdirAll(*dstPtr, 0755); err != nil {
		fmt.Printf("❌ Error creating destination root: %v\n", err)
		return
	}

	err := filepath.Walk(*srcPtr, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}

		relativePath, _ := filepath.Rel(*srcPtr, path)
		destPath := filepath.Join(*dstPtr, relativePath)

		if info.IsDir() {
			if strings.HasPrefix(info.Name(), ".") && info.Name() != "." {
				return filepath.SkipDir
			}
			return os.MkdirAll(destPath, info.Mode())
		}

		if info.Mode().IsRegular() {
			if strings.HasPrefix(info.Name(), ".") {
				return nil
			}

			if shouldExclude(path) {
				fmt.Printf("🚫 Skipping: %s\n", relativePath)
				return nil
			}

			return copyFile(path, destPath)
		}

		return nil
	})

	if err != nil {
		fmt.Printf("\n❌ Mirroring failed: %v\n", err)
	} else {
		fmt.Println("\n✨ Success! Your filtered vault is ready.")
		fmt.Println("👉 Next step: Zip the destination folder and import into Anytype.")
	}
}

func shouldExclude(path string) bool {
	if strings.HasSuffix(strings.ToLower(path), ".excalidraw.md") {
		return true
	}
	
	ext := strings.ToLower(filepath.Ext(path))
	return excludedExtensions[ext]
}

func copyFile(src, dst string) error {
	sourceFile, err := os.Open(src)
	if err != nil {
		return err
	}
	defer sourceFile.Close()

	destFile, err := os.Create(dst)
	if err != nil {
		return err
	}
	defer destFile.Close()

	_, err = io.Copy(destFile, sourceFile)
	if err != nil {
		return err
	}

	return destFile.Sync()
}
