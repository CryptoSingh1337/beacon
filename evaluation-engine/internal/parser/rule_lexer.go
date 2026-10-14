// Code generated from Rule.g4 by ANTLR 4.13.2. DO NOT EDIT.

package parser

import (
	"fmt"
	"github.com/antlr4-go/antlr/v4"
	"sync"
	"unicode"
)

// Suppress unused import error
var _ = fmt.Printf
var _ = sync.Once{}
var _ = unicode.IsLetter

type RuleLexer struct {
	*antlr.BaseLexer
	channelNames []string
	modeNames    []string
	// TODO: EOF string
}

var RuleLexerLexerStaticData struct {
	once                   sync.Once
	serializedATN          []int32
	ChannelNames           []string
	ModeNames              []string
	LiteralNames           []string
	SymbolicNames          []string
	RuleNames              []string
	PredictionContextCache *antlr.PredictionContextCache
	atn                    *antlr.ATN
	decisionToDFA          []*antlr.DFA
}

func rulelexerLexerInit() {
	staticData := &RuleLexerLexerStaticData
	staticData.ChannelNames = []string{
		"DEFAULT_TOKEN_CHANNEL", "HIDDEN",
	}
	staticData.ModeNames = []string{
		"DEFAULT_MODE",
	}
	staticData.LiteralNames = []string{
		"", "'('", "')'", "'and'", "'or'", "'not'", "'>='", "'<='", "'=='",
		"'>'", "'<'",
	}
	staticData.SymbolicNames = []string{
		"", "", "", "AND", "OR", "NOT", "GTE", "LTE", "EQ", "GT", "LT", "VARIABLE",
		"STRING", "NUMBER", "WS",
	}
	staticData.RuleNames = []string{
		"T__0", "T__1", "AND", "OR", "NOT", "GTE", "LTE", "EQ", "GT", "LT",
		"VARIABLE", "STRING", "NUMBER", "WS",
	}
	staticData.PredictionContextCache = antlr.NewPredictionContextCache()
	staticData.serializedATN = []int32{
		4, 0, 14, 111, 6, -1, 2, 0, 7, 0, 2, 1, 7, 1, 2, 2, 7, 2, 2, 3, 7, 3, 2,
		4, 7, 4, 2, 5, 7, 5, 2, 6, 7, 6, 2, 7, 7, 7, 2, 8, 7, 8, 2, 9, 7, 9, 2,
		10, 7, 10, 2, 11, 7, 11, 2, 12, 7, 12, 2, 13, 7, 13, 1, 0, 1, 0, 1, 1,
		1, 1, 1, 2, 1, 2, 1, 2, 1, 2, 1, 3, 1, 3, 1, 3, 1, 4, 1, 4, 1, 4, 1, 4,
		1, 5, 1, 5, 1, 5, 1, 6, 1, 6, 1, 6, 1, 7, 1, 7, 1, 7, 1, 8, 1, 8, 1, 9,
		1, 9, 1, 10, 1, 10, 5, 10, 60, 8, 10, 10, 10, 12, 10, 63, 9, 10, 1, 10,
		1, 10, 1, 10, 5, 10, 68, 8, 10, 10, 10, 12, 10, 71, 9, 10, 5, 10, 73, 8,
		10, 10, 10, 12, 10, 76, 9, 10, 1, 11, 1, 11, 1, 11, 1, 11, 5, 11, 82, 8,
		11, 10, 11, 12, 11, 85, 9, 11, 1, 11, 1, 11, 1, 12, 3, 12, 90, 8, 12, 1,
		12, 4, 12, 93, 8, 12, 11, 12, 12, 12, 94, 1, 12, 1, 12, 4, 12, 99, 8, 12,
		11, 12, 12, 12, 100, 3, 12, 103, 8, 12, 1, 13, 4, 13, 106, 8, 13, 11, 13,
		12, 13, 107, 1, 13, 1, 13, 0, 0, 14, 1, 1, 3, 2, 5, 3, 7, 4, 9, 5, 11,
		6, 13, 7, 15, 8, 17, 9, 19, 10, 21, 11, 23, 12, 25, 13, 27, 14, 1, 0, 5,
		2, 0, 65, 90, 97, 122, 3, 0, 48, 57, 65, 90, 97, 122, 4, 0, 10, 10, 13,
		13, 34, 34, 92, 92, 1, 0, 48, 57, 3, 0, 9, 10, 13, 13, 32, 32, 120, 0,
		1, 1, 0, 0, 0, 0, 3, 1, 0, 0, 0, 0, 5, 1, 0, 0, 0, 0, 7, 1, 0, 0, 0, 0,
		9, 1, 0, 0, 0, 0, 11, 1, 0, 0, 0, 0, 13, 1, 0, 0, 0, 0, 15, 1, 0, 0, 0,
		0, 17, 1, 0, 0, 0, 0, 19, 1, 0, 0, 0, 0, 21, 1, 0, 0, 0, 0, 23, 1, 0, 0,
		0, 0, 25, 1, 0, 0, 0, 0, 27, 1, 0, 0, 0, 1, 29, 1, 0, 0, 0, 3, 31, 1, 0,
		0, 0, 5, 33, 1, 0, 0, 0, 7, 37, 1, 0, 0, 0, 9, 40, 1, 0, 0, 0, 11, 44,
		1, 0, 0, 0, 13, 47, 1, 0, 0, 0, 15, 50, 1, 0, 0, 0, 17, 53, 1, 0, 0, 0,
		19, 55, 1, 0, 0, 0, 21, 57, 1, 0, 0, 0, 23, 77, 1, 0, 0, 0, 25, 89, 1,
		0, 0, 0, 27, 105, 1, 0, 0, 0, 29, 30, 5, 40, 0, 0, 30, 2, 1, 0, 0, 0, 31,
		32, 5, 41, 0, 0, 32, 4, 1, 0, 0, 0, 33, 34, 5, 97, 0, 0, 34, 35, 5, 110,
		0, 0, 35, 36, 5, 100, 0, 0, 36, 6, 1, 0, 0, 0, 37, 38, 5, 111, 0, 0, 38,
		39, 5, 114, 0, 0, 39, 8, 1, 0, 0, 0, 40, 41, 5, 110, 0, 0, 41, 42, 5, 111,
		0, 0, 42, 43, 5, 116, 0, 0, 43, 10, 1, 0, 0, 0, 44, 45, 5, 62, 0, 0, 45,
		46, 5, 61, 0, 0, 46, 12, 1, 0, 0, 0, 47, 48, 5, 60, 0, 0, 48, 49, 5, 61,
		0, 0, 49, 14, 1, 0, 0, 0, 50, 51, 5, 61, 0, 0, 51, 52, 5, 61, 0, 0, 52,
		16, 1, 0, 0, 0, 53, 54, 5, 62, 0, 0, 54, 18, 1, 0, 0, 0, 55, 56, 5, 60,
		0, 0, 56, 20, 1, 0, 0, 0, 57, 61, 7, 0, 0, 0, 58, 60, 7, 1, 0, 0, 59, 58,
		1, 0, 0, 0, 60, 63, 1, 0, 0, 0, 61, 59, 1, 0, 0, 0, 61, 62, 1, 0, 0, 0,
		62, 74, 1, 0, 0, 0, 63, 61, 1, 0, 0, 0, 64, 65, 5, 46, 0, 0, 65, 69, 7,
		0, 0, 0, 66, 68, 7, 1, 0, 0, 67, 66, 1, 0, 0, 0, 68, 71, 1, 0, 0, 0, 69,
		67, 1, 0, 0, 0, 69, 70, 1, 0, 0, 0, 70, 73, 1, 0, 0, 0, 71, 69, 1, 0, 0,
		0, 72, 64, 1, 0, 0, 0, 73, 76, 1, 0, 0, 0, 74, 72, 1, 0, 0, 0, 74, 75,
		1, 0, 0, 0, 75, 22, 1, 0, 0, 0, 76, 74, 1, 0, 0, 0, 77, 83, 5, 34, 0, 0,
		78, 79, 5, 92, 0, 0, 79, 82, 9, 0, 0, 0, 80, 82, 8, 2, 0, 0, 81, 78, 1,
		0, 0, 0, 81, 80, 1, 0, 0, 0, 82, 85, 1, 0, 0, 0, 83, 81, 1, 0, 0, 0, 83,
		84, 1, 0, 0, 0, 84, 86, 1, 0, 0, 0, 85, 83, 1, 0, 0, 0, 86, 87, 5, 34,
		0, 0, 87, 24, 1, 0, 0, 0, 88, 90, 5, 45, 0, 0, 89, 88, 1, 0, 0, 0, 89,
		90, 1, 0, 0, 0, 90, 92, 1, 0, 0, 0, 91, 93, 7, 3, 0, 0, 92, 91, 1, 0, 0,
		0, 93, 94, 1, 0, 0, 0, 94, 92, 1, 0, 0, 0, 94, 95, 1, 0, 0, 0, 95, 102,
		1, 0, 0, 0, 96, 98, 5, 46, 0, 0, 97, 99, 7, 3, 0, 0, 98, 97, 1, 0, 0, 0,
		99, 100, 1, 0, 0, 0, 100, 98, 1, 0, 0, 0, 100, 101, 1, 0, 0, 0, 101, 103,
		1, 0, 0, 0, 102, 96, 1, 0, 0, 0, 102, 103, 1, 0, 0, 0, 103, 26, 1, 0, 0,
		0, 104, 106, 7, 4, 0, 0, 105, 104, 1, 0, 0, 0, 106, 107, 1, 0, 0, 0, 107,
		105, 1, 0, 0, 0, 107, 108, 1, 0, 0, 0, 108, 109, 1, 0, 0, 0, 109, 110,
		6, 13, 0, 0, 110, 28, 1, 0, 0, 0, 11, 0, 61, 69, 74, 81, 83, 89, 94, 100,
		102, 107, 1, 6, 0, 0,
	}
	deserializer := antlr.NewATNDeserializer(nil)
	staticData.atn = deserializer.Deserialize(staticData.serializedATN)
	atn := staticData.atn
	staticData.decisionToDFA = make([]*antlr.DFA, len(atn.DecisionToState))
	decisionToDFA := staticData.decisionToDFA
	for index, state := range atn.DecisionToState {
		decisionToDFA[index] = antlr.NewDFA(state, index)
	}
}

// RuleLexerInit initializes any static state used to implement RuleLexer. By default the
// static state used to implement the lexer is lazily initialized during the first call to
// NewRuleLexer(). You can call this function if you wish to initialize the static state ahead
// of time.
func RuleLexerInit() {
	staticData := &RuleLexerLexerStaticData
	staticData.once.Do(rulelexerLexerInit)
}

// NewRuleLexer produces a new lexer instance for the optional input antlr.CharStream.
func NewRuleLexer(input antlr.CharStream) *RuleLexer {
	RuleLexerInit()
	l := new(RuleLexer)
	l.BaseLexer = antlr.NewBaseLexer(input)
	staticData := &RuleLexerLexerStaticData
	l.Interpreter = antlr.NewLexerATNSimulator(l, staticData.atn, staticData.decisionToDFA, staticData.PredictionContextCache)
	l.channelNames = staticData.ChannelNames
	l.modeNames = staticData.ModeNames
	l.RuleNames = staticData.RuleNames
	l.LiteralNames = staticData.LiteralNames
	l.SymbolicNames = staticData.SymbolicNames
	l.GrammarFileName = "Rule.g4"
	// TODO: l.EOF = antlr.TokenEOF

	return l
}

// RuleLexer tokens.
const (
	RuleLexerT__0     = 1
	RuleLexerT__1     = 2
	RuleLexerAND      = 3
	RuleLexerOR       = 4
	RuleLexerNOT      = 5
	RuleLexerGTE      = 6
	RuleLexerLTE      = 7
	RuleLexerEQ       = 8
	RuleLexerGT       = 9
	RuleLexerLT       = 10
	RuleLexerVARIABLE = 11
	RuleLexerSTRING   = 12
	RuleLexerNUMBER   = 13
	RuleLexerWS       = 14
)
