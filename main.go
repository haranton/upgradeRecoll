package main

import (
	"bufio"
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/fatih/color"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Println("Usage: rgrepall [init|update|search] [args]")
		os.Exit(1)
	}

	home, _ := os.UserHomeDir()
	configDir := filepath.Join(home, ".local", "share", "rgrepall")

	switch os.Args[1] {
	case "init":
		if len(os.Args) < 3 {
			fmt.Println("Usage: rgrepall init <path>")
			os.Exit(1)
		}
		path := os.Args[2]
		os.MkdirAll(configDir, 0755)
		conf := fmt.Sprintf("topdirs = %s\n", path)
		os.WriteFile(filepath.Join(configDir, "recoll.conf"), []byte(conf), 0644)
		fmt.Println("Config created at", configDir)
		exec.Command("recollindex", "-c", configDir, "-s", "ru").Run()

	case "update":
		cmd := exec.Command("recollindex", "-c", configDir)
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr
		cmd.Run()

	case "search":
		if len(os.Args) < 3 {
			fmt.Println("Usage: rgrepall search <query>")
			os.Exit(1)
		}
		query := os.Args[2]
		searchRecoll(configDir, query)

	default:
		fmt.Println("Unknown command:", os.Args[1])
	}
}

func searchRecoll(configDir, query string) {
	cmd := exec.Command("recollq", "-c", configDir, "-b", query)
	var out bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		fmt.Println("Search error:", err)
		return
	}

	scanner := bufio.NewScanner(&out)
	re := regexp.MustCompile(`file://([^]]+)`)
	for scanner.Scan() {
		line := scanner.Text()
		match := re.FindStringSubmatch(line)
		if len(match) < 2 {
			continue
		}

		filePath := match[1]

		showMatchContext(filePath, query)
	}
}

func showMatchContext(filePath, query string) {
	f, err := os.Open(filePath)
	if err != nil {
		fmt.Println("Error reading file:", err)
		return
	}
	defer f.Close()

	queryLower := strings.ToLower(query)
	scanner := bufio.NewScanner(f)
	lineNum := 1

	for scanner.Scan() {
		text := scanner.Text()
		if strings.Contains(strings.ToLower(text), queryLower) {

			gray := color.New(color.FgHiBlack).SprintFunc()
			cyan := color.New(color.FgCyan).SprintFunc()
			yellow := color.New(color.FgYellow, color.Bold).SprintFunc()

			highlighted := regexp.MustCompile("(?i)"+query).
				ReplaceAllStringFunc(text, func(s string) string {
					return yellow(s)
				})

			fmt.Printf("%s:%s: %s\n",
				gray(filePath),
				cyan(fmt.Sprintf("%d", lineNum)),
				highlighted)
		}
		lineNum++
	}
}
