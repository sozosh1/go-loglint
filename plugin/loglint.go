package main

import (
	"github.com/sozoshi/go-loglint/loglint"
	"golang.org/x/tools/go/analysis"
)

func New(conf any) ([]*analysis.Analyzer, error) {
	settings, err := loglint.ParseSettings(conf)
	if err != nil {
		return nil, err
	}
	return []*analysis.Analyzer{loglint.NewAnalyzer(settings)}, nil
}

func main() {}
