package main

import (
	"archive/zip"
	"compress/gzip"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

func main() {
	inPath := flag.String("in", "", "The path to the input file or directory (required)")
	outPath := flag.String("out", "", "The path for the output file (optional)")
	decompress := flag.Bool("d", false, "Enable decompression mode")
	level := flag.Int("level", 6, "Compression level (1-9)")

	flag.Parse()

	if *inPath == "" {
		fmt.Println("Error: -in path is required")
		flag.Usage()
		os.Exit(1)
	}

	if *level < 1 || *level > 9 {
		fmt.Println("Error: -level must be between 1 and 9")
		os.Exit(1)
	}

	info, err := os.Stat(*inPath)
	if os.IsNotExist(err) {
		fmt.Printf("Error: input path %s does not exist\n", *inPath)
		os.Exit(1)
	}

	if *decompress {
		if err := handleDecompression(*inPath, *outPath); err != nil {
			fmt.Printf("Decompression error: %v\n", err)
			os.Exit(1)
		}
	} else {
		if err := handleCompression(*inPath, *outPath, *level, info.IsDir()); err != nil {
			fmt.Printf("Compression error: %v\n", err)
			os.Exit(1)
		}
	}
}

func handleCompression(in, out string, level int, isDir bool) error {
	if isDir {
		if out == "" {
			out = in + ".zip"
		}
		return compressDir(in, out)
	}

	if out == "" {
		out = in + ".gz"
	}
	return compressFile(in, out, level)
}

func compressFile(in, out string, level int) error {
	inFile, err := os.Open(in)
	if err != nil {
		return err
	}
	defer inFile.Close()

	outFile, err := os.Create(out)
	if err != nil {
		return err
	}
	defer outFile.Close()

	gw, err := gzip.NewWriterLevel(outFile, level)
	if err != nil {
		return err
	}
	defer gw.Close()

	_, err = io.Copy(gw, inFile)
	return err
}

func compressDir(in, out string) error {
	outFile, err := os.Create(out)
	if err != nil {
		return err
	}
	defer outFile.Close()

	zw := zip.NewWriter(outFile)
	defer zw.Close()

	return filepath.Walk(in, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}

		if info.IsDir() {
			return nil
		}

		relPath, err := filepath.Rel(in, path)
		if err != nil {
			return err
		}

		f, err := zw.Create(relPath)
		if err != nil {
			return err
		}

		file, err := os.Open(path)
		if err != nil {
			return err
		}
		defer file.Close()

		_, err = io.Copy(f, file)
		return err
	})
}

func handleDecompression(in, out string) error {
	if strings.HasSuffix(in, ".gz") {
		if out == "" {
			out = strings.TrimSuffix(in, ".gz")
		}
		return decompressGzip(in, out)
	} else if strings.HasSuffix(in, ".zip") {
		if out == "" {
			out = strings.TrimSuffix(in, ".zip")
		}
		return decompressZip(in, out)
	}
	return fmt.Errorf("unsupported file extension for decompression: %s", in)
}

func decompressGzip(in, out string) error {
	inFile, err := os.Open(in)
	if err != nil {
		return err
	}
	defer inFile.Close()

	gr, err := gzip.NewReader(inFile)
	if err != nil {
		return err
	}
	defer gr.Close()

	outFile, err := os.Create(out)
	if err != nil {
		return err
	}
	defer outFile.Close()

	_, err = io.Copy(outFile, gr)
	return err
}

func decompressZip(in, out string) error {
	r, err := zip.OpenReader(in)
	if err != nil {
		return err
	}
	defer r.Close()

	if err := os.MkdirAll(out, 0755); err != nil {
		return err
	}

	for _, f := range r.File {
		fpath := filepath.Join(out, f.Name)

		if f.FileInfo().IsDir() {
			os.MkdirAll(fpath, os.ModePerm)
			continue
		}

		if err := os.MkdirAll(filepath.Dir(fpath), os.ModePerm); err != nil {
			return err
		}

		outFile, err := os.OpenFile(fpath, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, f.Mode())
		if err != nil {
			return err
		}

		rc, err := f.Open()
		if err != nil {
			outFile.Close()
			return err
		}

		_, err = io.Copy(outFile, rc)
		outFile.Close()
		rc.Close()

		if err != nil {
			return err
		}
	}
	return nil
}
