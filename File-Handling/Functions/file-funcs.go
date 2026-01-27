package functions

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
	"time"
)

func FileExists(path string) (bool, error) {
	_, err := os.Lstat(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return false, nil
		}
		return false, err
	}
	return true, nil
}

func Createfile(path string) (*os.File, error) {
	file, err := os.Create(path)
	if err != nil {
		return nil, err
	}
	return file, nil
}

func CountCharacters(path string) int {
	file, err := os.Open(path)
	if err != nil {
		panic(err)
	}
	defer file.Close()
	scanner := bufio.NewScanner(file)
	letters := []string{}
	for scanner.Scan() {
		line := scanner.Text()
		fmt.Println(line)
		lineLetters := strings.Split(line, "")
		fmt.Println(len(lineLetters))
		letters = append(letters, lineLetters...)
	}

	return len(letters)
}
func DeleteFile(path string) error {
	return os.Remove(path)
}
func FileStats(path string) (int64, time.Time, error) {
	info, err := os.Lstat(path)
	if err != nil {
		return -1, time.Time{}, err
	}
	size := info.Size()
	modTime := info.ModTime()
	return size, modTime, nil
}

func CopyFile(srcPath string, destPath string) error {

	src, err := os.Open(srcPath)
	if err != nil {
		return err
	}
	defer src.Close()
	dest, err := os.Create(destPath)
	if err != nil {
		return err
	}
	defer dest.Close()
	_, err = io.Copy(dest, src)
	if err != nil {
		return err
	}
	return dest.Sync()
}
