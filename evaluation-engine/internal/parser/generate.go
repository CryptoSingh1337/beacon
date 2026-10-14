// Package parser internal/parser/generate.go
package parser

//go:generate java -Xmx500M -jar ../../third_party/antlr/antlr-4.13.2-complete.jar -Dlanguage=Go -visitor -package parser -Xexact-output-dir -o . Rule.g4
