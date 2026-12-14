package core

import (
	"archive/zip"
	"fmt"
	"os"
)

// WriteZip 把切好的块打成 zip：每块一个 txt，带「第 i / n 块」的头
func WriteZip(path string, chunks []string) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()
	zw := zip.NewWriter(f)
	for i, c := range chunks {
		name := fmt.Sprintf("纯净对话_%03d.txt", i+1)
		w, err := zw.Create(name)
		if err != nil {
			return err
		}
		head := fmt.Sprintf("# 第 %d / %d 块\n\n", i+1, len(chunks))
		if _, err := w.Write([]byte(head + c)); err != nil {
			return err
		}
	}
	return zw.Close()
}
