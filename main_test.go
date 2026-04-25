package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestCompressDecompressFile(t *testing.T) {
	tempDir, err := os.MkdirTemp("", "compress_test")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(tempDir)

	inPath := filepath.Join(tempDir, "test.txt")
	content := []byte("Hello, world! This is a test file for compression.")
	if err := os.WriteFile(inPath, content, 0644); err != nil {
		t.Fatal(err)
	}

	outGz := filepath.Join(tempDir, "test.txt.gz")
	if err := compressFile(inPath, outGz, 6); err != nil {
		t.Fatalf("Failed to compress: %v", err)
	}

	decompressedPath := filepath.Join(tempDir, "decompressed.txt")
	if err := decompressGzip(outGz, decompressedPath); err != nil {
		t.Fatalf("Failed to decompress: %v", err)
	}

	decompressedContent, err := os.ReadFile(decompressedPath)
	if err != nil {
		t.Fatal(err)
	}

	if string(decompressedContent) != string(content) {
		t.Errorf("Expected %q, got %q", string(content), string(decompressedContent))
	}
}

func TestCompressDecompressDir(t *testing.T) {
	tempDir, err := os.MkdirTemp("", "dir_compress_test")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(tempDir)

	sourceDir := filepath.Join(tempDir, "source")
	if err := os.Mkdir(sourceDir, 0755); err != nil {
		t.Fatal(err)
	}

	file1 := filepath.Join(sourceDir, "file1.txt")
	if err := os.WriteFile(file1, []byte("file1 content"), 0644); err != nil {
		t.Fatal(err)
	}

	subDir := filepath.Join(sourceDir, "subdir")
	if err := os.Mkdir(subDir, 0755); err != nil {
		t.Fatal(err)
	}
	file2 := filepath.Join(subDir, "file2.txt")
	if err := os.WriteFile(file2, []byte("file2 content"), 0644); err != nil {
		t.Fatal(err)
	}

	outZip := filepath.Join(tempDir, "test.zip")
	if err := compressDir(sourceDir, outZip); err != nil {
		t.Fatalf("Failed to compress dir: %v", err)
	}

	destDir := filepath.Join(tempDir, "destination")
	if err := decompressZip(outZip, destDir); err != nil {
		t.Fatalf("Failed to decompress zip: %v", err)
	}

	for _, f := range []string{"file1.txt", "subdir/file2.txt"} {
		origPath := filepath.Join(sourceDir, f)
		decPath := filepath.Join(destDir, f)

		origContent, _ := os.ReadFile(origPath)
		decContent, _ := os.ReadFile(decPath)

		if string(origContent) != string(decContent) {
			t.Errorf("File %s content mismatch. Expected %q, got %q", f, string(origContent), string(decContent))
		}
	}
}
