package logging

import (
	"bytes"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"strings"
	"sync"
	"testing"
)

type recordingFormatter struct{ entries []LogEntry }

func (f *recordingFormatter) Format(entry LogEntry) ([]byte, error) {
	f.entries = append(f.entries, entry)
	return []byte(entry.Message + "\n"), nil
}
func newRecordedLogger() (*Logger, *recordingFormatter, *bytes.Buffer) {
	formatter := &recordingFormatter{}
	output := &bytes.Buffer{}
	return New(Config{Level: DEBUG, Output: output, Formatter: formatter, CallerDepth: 2}), formatter, output
}

func TestLoggerPrintfLevels(t *testing.T) {
	logger, formatter, output := newRecordedLogger()
	for _, level := range []struct {
		name string
		log  func(string, ...interface{})
		want Level
	}{
		{"debug", logger.Debug, DEBUG}, {"info", logger.Info, INFO}, {"warn", logger.Warn, WARN}, {"error", logger.Error, ERROR},
	} {
		level.log("formatted %s %d", "value", 42)
		entry := formatter.entries[len(formatter.entries)-1]
		if entry.Message != "formatted value 42" || entry.Level != level.want {
			t.Fatalf("%s: %+v", level.name, entry)
		}
		if len(entry.Fields) != 0 {
			t.Fatal("printf arguments became structured fields")
		}
	}
	if strings.Contains(output.String(), "%!") {
		t.Fatal(output.String())
	}
}

func TestLoggerFieldsAndWith(t *testing.T) {
	base, formatter, _ := newRecordedLogger()
	supplied := map[string]interface{}{"service": "example", "status": 100}
	parent := base.WithFields(supplied)
	supplied["service"] = "changed externally"
	derived := parent.With("method", "GET", "status", 200, "status", 201)
	expected := parent.WithFields(map[string]interface{}{"method": "GET", "status": 201})
	derived.Info("HTTP request")
	expected.Info("HTTP request")
	a, b := formatter.entries[0], formatter.entries[1]
	if !reflect.DeepEqual(a.Fields, b.Fields) {
		t.Fatalf("%v != %v", a.Fields, b.Fields)
	}
	if a.Message != "HTTP request" || a.Fields["service"] != "example" {
		t.Fatalf("%+v", a)
	}
	if parent.fields["status"] != 100 || len(parent.fields) != 2 || len(base.fields) != 0 {
		t.Fatal("parent mutated")
	}
	if derived == parent || derived == expected {
		t.Fatal("derivation reused the receiver")
	}
}

func TestLoggerEmptyFields(t *testing.T) {
	base, _, _ := newRecordedLogger()
	parent := base.With("inherited", true)
	for _, derived := range []*Logger{parent.With(), parent.WithFields(nil), parent.WithFields(map[string]interface{}{})} {
		if derived == parent || !reflect.DeepEqual(derived.fields, parent.fields) {
			t.Fatal("empty derivation lost fields or reused receiver")
		}
	}
	// Empty string keys are supported, matching WithFields.
	if got := base.With("", 1).fields[""]; got != 1 {
		t.Fatal(got)
	}
}

func captureStderr(t *testing.T, fn func()) string {
	t.Helper()
	original := os.Stderr
	reader, writer, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	os.Stderr = writer
	defer func() { os.Stderr = original; reader.Close(); writer.Close() }()
	fn()
	if err = writer.Close(); err != nil {
		t.Fatal(err)
	}
	data, err := io.ReadAll(reader)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}
func TestLoggerInvalidWith(t *testing.T) {
	for _, test := range []struct {
		name       string
		args       []any
		diagnostic string
	}{
		{"odd", []any{"valid", "secret-value", "orphan"}, "expected key/value pairs"},
		{"non-string", []any{"valid", "secret-value", 123, "another-secret"}, "key at argument 2 must be a string"},
	} {
		t.Run(test.name, func(t *testing.T) {
			base, formatter, _ := newRecordedLogger()
			parent := base.With("inherited", true)
			var child *Logger
			diagnostic := captureStderr(t, func() { child = parent.With(test.args...) })
			if !strings.Contains(diagnostic, test.diagnostic) || strings.Contains(diagnostic, "secret") {
				t.Fatalf("unexpected diagnostic: %q", diagnostic)
			}
			if child == parent || !reflect.DeepEqual(child.fields, parent.fields) {
				t.Fatal("invalid batch was partially applied")
			}
			child.Info("still chainable")
			if formatter.entries[0].Message != "still chainable" || !reflect.DeepEqual(formatter.entries[0].Fields, parent.fields) {
				t.Fatal(formatter.entries)
			}
		})
	}
}

func TestLoggerCallerPreserved(t *testing.T) {
	logger, formatter, _ := newRecordedLogger()
	_, file, line, _ := runtime.Caller(0)
	logger.With("structured", true).Info("caller")
	entry := formatter.entries[0]
	if entry.File != filepath.Base(file) || entry.Line != line+1 {
		t.Fatalf("caller changed: %+v, wanted %s:%d", entry, filepath.Base(file), line+1)
	}
	if logger.With().callerDepth != logger.callerDepth {
		t.Fatal("caller depth not inherited")
	}
}

func TestLoggerConcurrentDerivedUseAndSetLevel(t *testing.T) {
	base, formatter, output := newRecordedLogger()
	const goroutines, iterations = 12, 50
	var workers sync.WaitGroup
	for n := 0; n < goroutines; n++ {
		workers.Add(1)
		go func(id int) {
			defer workers.Done()
			for i := 0; i < iterations; i++ {
				base.SetLevel(Level(i % 2))
				base.With("worker", id).WithFields(map[string]interface{}{"iteration": i}).Info("work %d", i)
			}
		}(n)
	}
	workers.Wait()
	if len(formatter.entries) != goroutines*iterations {
		t.Fatalf("lost entries: %d", len(formatter.entries))
	}
	if strings.Count(output.String(), "\n") != goroutines*iterations || strings.Contains(output.String(), "%!") {
		t.Fatal("corrupted output")
	}
}

func TestLoggerDerivedLevelSnapshot(t *testing.T) {
	base, formatter, _ := newRecordedLogger()
	child := base.With("child", true)
	base.SetLevel(ERROR)
	child.Info("child keeps its original threshold")
	base.Info("filtered")
	if len(formatter.entries) != 1 {
		t.Fatalf("level inheritance changed: %d entries", len(formatter.entries))
	}
}

func TestExistingFormattersAcceptWithFields(t *testing.T) {
	t.Setenv("ENV", "production")
	for _, formatter := range []Formatter{&TextFormatter{}, &JSONFormatter{}, NewSmartFormatter()} {
		t.Run(fmt.Sprintf("%T", formatter), func(t *testing.T) {
			var output bytes.Buffer
			logger := New(Config{Level: DEBUG, Output: &output, Formatter: formatter})
			logger.With("method", "GET", "status", 200).Info("HTTP request")
			if !strings.Contains(output.String(), "HTTP request") || !strings.Contains(output.String(), "GET") || strings.Contains(output.String(), "%!") {
				t.Fatal(output.String())
			}
		})
	}
}

type loggingStringer struct{ logger *Logger }

func (s loggingStringer) String() string {
	s.logger.Info("nested printf argument")
	return "value"
}
func TestLoggerFormatsArgumentsOutsideOutputLock(t *testing.T) {
	logger, formatter, _ := newRecordedLogger()
	logger.Info("outer %s", loggingStringer{logger})
	if len(formatter.entries) != 2 || formatter.entries[1].Message != "outer value" {
		t.Fatal(formatter.entries)
	}
}
