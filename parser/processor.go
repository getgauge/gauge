/*----------------------------------------------------------------
 *  Copyright (c) ThoughtWorks, Inc.
 *  Licensed under the Apache License, Version 2.0
 *  See LICENSE in the project root for license information.
 *----------------------------------------------------------------*/

package parser

import (
	"fmt"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/getgauge/gauge/gauge"
)

func processSpec(parser *SpecParser, token *Token) ([]error, bool) {
	return []error{}, false
}

func processTearDown(parser *SpecParser, token *Token) ([]error, bool) {
	if len(token.Value) < 3 {
		return []error{fmt.Errorf("Teardown should have at least three underscore characters")}, true
	}
	return []error{}, false
}

func processDataTable(parser *SpecParser, token *Token) ([]error, bool) {
	if len(strings.TrimSpace(strings.Replace(token.Value, "table:", "", 1))) == 0 {
		return []error{fmt.Errorf("Table location not specified")}, true
	}
	return []error{}, false
}

func processScenario(parser *SpecParser, token *Token) ([]error, bool) {
	if len(strings.TrimSpace(token.Value)) < 1 {
		return []error{fmt.Errorf("Scenario heading should have at least one character")}, true
	}
	parser.clearState()
	return []error{}, false
}

func processComment(parser *SpecParser, token *Token) ([]error, bool) {
	parser.clearState()
	addStates(&parser.currentState, commentScope)
	return []error{}, false
}

func processTag(parser *SpecParser, token *Token) ([]error, bool) {
	if isInState(parser.currentState, tagsScope) {
		retainStates(&parser.currentState, tagsScope)
	} else {
		parser.clearState()
	}
	tokens := splitAndTrimTags(token.Value)

	for _, tagValue := range tokens {
		if len(tagValue) > 0 {
			token.Args = append(token.Args, tagValue)
		}
	}
	return []error{}, false
}

func processTable(parser *SpecParser, token *Token) ([]error, bool) {
	var buffer strings.Builder
	shouldEscape := false
	var errs []error
	for i, element := range token.Value {
		if i == 0 {
			continue
		}
		if shouldEscape {
			_, err := buffer.WriteRune(element)
			if err != nil {
				errs = append(errs, err)
			}
			shouldEscape = false
			continue
		}
		if element == '\\' {
			shouldEscape = true
			continue
		} else if element == '|' {
			trimmedValue := strings.TrimSpace(buffer.String())

			if token.Kind == gauge.TableHeader {
				if len(trimmedValue) == 0 {
					errs = append(errs, fmt.Errorf("Table header should not be blank"))
				} else if arrayContains(token.Args, trimmedValue) {
					errs = append(errs, fmt.Errorf("Table header cannot have repeated column values"))
				}
			}
			token.Args = append(token.Args, trimmedValue)
			buffer.Reset()
		} else {
			_, err := buffer.WriteRune(element)
			if err != nil {
				errs = append(errs, err)
			}
		}
	}

	if !isInState(parser.currentState, tableScope) {
		addStates(&parser.currentState, tableScope)
	} else {
		addStates(&parser.currentState, tableDataScope)
	}

	return errs, false
}

// processTable decodes the values for execution. Only revisit rows with escapes
// to retain their spelling for formatting, respecting the same escaped delimiters.
func (token *Token) preserveTableEscapes(table *gauge.Table) {
	if !strings.ContainsRune(token.Value, '\\') {
		return
	}
	column, start, lastEscape := 0, 1, -1
	for i := 1; i < len(token.Value); i++ {
		switch token.Value[i] {
		case '\\':
			lastEscape = i
			i++ // The escaped byte cannot start a delimiter or another escape.
		case '|':
			if lastEscape >= start && column < len(token.Args) {
				source := escapedCellSource(token.Value[start:i], lastEscape-start)
				table.PreserveCellEscape(column, token.Args[column], source)
			}
			start = i + 1
			column++
		}
	}
}

// Trim table padding, but keep the last escaped rune even if it is whitespace.
func escapedCellSource(cell string, lastEscape int) string {
	_, size := utf8.DecodeRuneInString(cell[lastEscape+1:])
	end := lastEscape + 1 + size
	end += len(strings.TrimRightFunc(cell[end:], unicode.IsSpace))
	// A short escaped cell should not keep the entire input line alive.
	return strings.Clone(strings.TrimLeftFunc(cell[:end], unicode.IsSpace))
}

func splitAndTrimTags(tag string) []string {
	listOfTags := strings.Split(tag, ",")
	for i, aTag := range listOfTags {
		listOfTags[i] = strings.TrimSpace(aTag)
	}
	return listOfTags
}
