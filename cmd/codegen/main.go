package main

import (
	"flag"
	"fmt"
	"os"
	"strings"
	"text/template"
	"unicode"
	"unicode/utf8"

	"github.com/harvester/hvperf/cmd/codegen/tmpl"
)

func main() {
	name := flag.String("suite", "", "name of the test suite to generate. also used in the output of the 'list' command.")
	packageName := flag.String("package", "", "name of the package to generate. if not specified, the suite name will be used as the package name.")
	description := flag.String("description", "", "short description of the test suite used in the output of the 'list' command")
	flag.Parse()

	if name == nil || *name == "" {
		fmt.Fprintf(os.Stderr, "suite name is required\n")
		os.Exit(1)
	}

	if packageName == nil || *packageName == "" {
		packageName = name
	}

	funcMap := template.FuncMap{
		"lower": strings.ToLower,
		"title": title,
	}
	parsed := template.Must(template.New("hvperf-tmpl").Funcs(funcMap).Parse(tmpl.SuiteTmpl))
	if err := parsed.Execute(os.Stdout, SuiteTmplData{
		Name:                  *name,
		PackageName:           *packageName,
		Description:           *description,
		GlobalOptionsFieldTag: "`mapstructure:\",squash\" yaml:\"-\"`",
	}); err != nil {
		fmt.Fprintf(os.Stderr, "failed to execute template: %v\n", err)
		os.Exit(1)
	}
}

type SuiteTmplData struct {
	Name                  string
	PackageName           string
	Description           string
	GlobalOptionsFieldTag string
}

func title(s string) string {
	if s == "" {
		return ""
	}
	r, size := utf8.DecodeRuneInString(s)
	return string(unicode.ToUpper(r)) + s[size:]
}
