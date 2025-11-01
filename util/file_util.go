package util

import (
	// "fmt"
	"bufio"
	"io"
	"os"
	"path/filepath"
	"strings"
)


func CopyFile(src, dst string, modifications map[string]string) error {
	source, err := os.Open(src)
	if err != nil {
		return err
	}
	defer source.Close()
	
	srcInfo, err := source.Stat()
	if err != nil {
		return err
	}

	destFile, err := os.OpenFile(dst, os.O_RDWR|os.O_CREATE|os.O_TRUNC, srcInfo.Mode())
    if err != nil {
        return err
    }
    defer destFile.Close()

	reader := bufio.NewReader(source)
	var content []string
	for {
		line, err := reader.ReadString('\n')
		if err == io.EOF {
			break
		}
		if strings.Contains(line, "demo") {
			continue
		}

		if strings.Contains(src, "requirements-local.txt") {
			if strings.Contains(line, "sample") {
				continue
			}
		}

		var isUpdated = false
		for old, new := range modifications {
			if strings.Contains(line, old) {
				newLine := strings.Replace(line, old, new, -1)
				content = append(content, newLine)
				isUpdated = true
			}
		}
		if !isUpdated {
			content = append(content, line)
		}
	}
	for _, line := range content {
		destFile.WriteString(line)
	}

	// if _, err = io.Copy(destFile, source); err != nil {
	// 	return err
	// }
	return nil
}


func CopyDir(src, dst string, modifications map[string]string, ignoreDirs []string) error {
	info, err := os.Stat(src)
	if err != nil {
		return err
	}
	err = os.MkdirAll(dst, info.Mode())
	if err != nil {
		return err
	}
	
	entries, err := os.ReadDir(src)
	if err != nil {
		return err
	}
	for _, entry := range entries {
		fileName := entry.Name()
		fileInfo, err := entry.Info()
		if err != nil {
			return err
		}

		srcPath := filepath.Join(src, fileName)
		if fileInfo.IsDir() && isIgnoreDir(fileName, ignoreDirs) {
			continue
		}

		newFileName := searchFileName(fileName, modifications)
		var dstPath string
		if newFileName != "" {
			dstPath = filepath.Join(dst, newFileName)
		} else {
			dstPath = filepath.Join(dst, fileName)
		}
		
		if fileInfo.IsDir() {
			err = CopyDir(srcPath, dstPath, modifications, ignoreDirs)
			if err != nil {
				return err
			}
		} else {
			err = CopyFile(srcPath, dstPath, modifications)
			if err != nil {
				return err
			}
		}
	}
	return nil
}


func IsDirExists(path string) bool {
	if _, err := os.Stat(path); err == nil {
		return true
	 }
	return false
}

func searchFileName(originName string, modifications map[string]string) string {
	var newName string
	for old, new := range modifications {
		if strings.HasPrefix(originName, old) {
			newName = strings.Replace(originName, old, new, 1)
		}
		if strings.HasSuffix(originName, old) {
			newName = strings.Replace(originName, old, new, 1)
		}
	}
	return newName
}

func isIgnoreDir(dirName string, ignores []string) bool {
	for _, name := range ignores {
		if name == dirName {
			return true
		}
	}
	return false
}
