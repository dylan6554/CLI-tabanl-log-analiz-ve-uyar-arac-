package main

import (
	"bufio"
	"encoding/csv"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"gopkg.in/yaml.v3"
)

type Rule struct {
	ID       string
	Match    string
	Regex    string
	Severity string
}

type RuleFile struct {
	Rules []Rule
}

type Event struct {
	Time     time.Time
	RuleID   string
	Severity string
	Line     string
}

func izleme() {

	log := os.Args[2]
	kural := os.Args[3]
	csvv := os.Args[4]

	kurallar, err := loadRules(kural)
	if err != nil {
		fmt.Println("Kurallar yüklenemedi:", err)
		os.Exit(1)
	}

	logdosya, err := os.Open(log)
	if err != nil {
		fmt.Println("Log dosyası açılamadı:", err)
		os.Exit(1)
	}
	defer logdosya.Close()

	csvdosya, err := os.OpenFile(csvv, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
	if err != nil {
		fmt.Println("CSV dosyası açılamadı:", err)
		os.Exit(1)
	}
	defer csvdosya.Close()

	writer := csv.NewWriter(csvdosya)

	durum, _ := csvdosya.Stat()
	if durum.Size() == 0 {
		writer.Write([]string{"time", "rule", "severity", "message"})
		writer.Flush()
	}

	logdosya.Seek(0, os.SEEK_END)
	reader := bufio.NewReader(logdosya)

	fmt.Println("Log izleniyor:", log)

	for {
		line, err := reader.ReadString('\n')
		if err != nil {
			time.Sleep(300 * time.Millisecond)
			continue
		}

		for _, kural := range kurallar {
			if matchRule(line, kural) {
				event := Event{
					Time:     time.Now(),
					RuleID:   kural.ID,
					Severity: kural.Severity,
					Line:     strings.TrimSpace(line),
				}

				writeCSV(writer, event)
			}
		}
	}
}

func loadRules(path string) ([]Rule, error) {

	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	var rf RuleFile
	ext := filepath.Ext(path)

	switch ext {
	case ".yaml":
		err = yaml.Unmarshal(data, &rf)
	case ".json":
		err = json.Unmarshal(data, &rf)
	default:
		return nil, errors.New("kural dosyası yaml veya json olmalı")
	}

	return rf.Rules, err
}

func matchRule(line string, rule Rule) bool {

	if rule.Match != "" && strings.Contains(line, rule.Match) {
		return true
	}

	if rule.Regex != "" {
		re := regexp.MustCompile(rule.Regex)
		return re.MatchString(line)
	}

	return false
}

func printAlert(e Event) {
	fmt.Printf("[%s] %s | %s\n",
		e.Severity,
		e.RuleID,
		e.Line,
	)
}

func writeCSV(w *csv.Writer, e Event) {

	w.Write([]string{
		e.Time.Format(time.RFC3339),
		e.RuleID,
		e.Severity,
		e.Line,
	})
	w.Flush()
}
