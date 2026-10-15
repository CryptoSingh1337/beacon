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
		"", "'('", "')'", "'['", "','", "']'", "'and'", "'or'", "'not'", "'in'",
		"'one'", "'of'", "'>='", "'<='", "'=='", "'>'", "'<'",
	}
	staticData.SymbolicNames = []string{
		"", "", "", "", "", "", "AND", "OR", "NOT", "IN", "ONE", "OF", "GTE",
		"LTE", "EQ", "GT", "LT", "VARIABLE", "STRING", "NUMBER", "WS",
	}
	staticData.RuleNames = []string{
		"T__0", "T__1", "T__2", "T__3", "T__4", "AND", "OR", "NOT", "IN", "ONE",
		"OF", "GTE", "LTE", "EQ", "GT", "LT", "VARIABLE", "STRING", "NUMBER",
		"WS",
	}
	staticData.PredictionContextCache = antlr.NewPredictionContextCache()
	staticData.serializedATN = []int32{
		4, 0, 20, 139, 6, -1, 2, 0, 7, 0, 2, 1, 7, 1, 2, 2, 7, 2, 2, 3, 7, 3, 2,
		4, 7, 4, 2, 5, 7, 5, 2, 6, 7, 6, 2, 7, 7, 7, 2, 8, 7, 8, 2, 9, 7, 9, 2,
		10, 7, 10, 2, 11, 7, 11, 2, 12, 7, 12, 2, 13, 7, 13, 2, 14, 7, 14, 2, 15,
		7, 15, 2, 16, 7, 16, 2, 17, 7, 17, 2, 18, 7, 18, 2, 19, 7, 19, 1, 0, 1,
		0, 1, 1, 1, 1, 1, 2, 1, 2, 1, 3, 1, 3, 1, 4, 1, 4, 1, 5, 1, 5, 1, 5, 1,
		5, 1, 6, 1, 6, 1, 6, 1, 7, 1, 7, 1, 7, 1, 7, 1, 8, 1, 8, 1, 8, 1, 9, 1,
		9, 1, 9, 1, 9, 1, 10, 1, 10, 1, 10, 1, 11, 1, 11, 1, 11, 1, 12, 1, 12,
		1, 12, 1, 13, 1, 13, 1, 13, 1, 14, 1, 14, 1, 15, 1, 15, 1, 16, 1, 16, 5,
		16, 88, 8, 16, 10, 16, 12, 16, 91, 9, 16, 1, 16, 1, 16, 1, 16, 5, 16, 96,
		8, 16, 10, 16, 12, 16, 99, 9, 16, 5, 16, 101, 8, 16, 10, 16, 12, 16, 104,
		9, 16, 1, 17, 1, 17, 1, 17, 1, 17, 5, 17, 110, 8, 17, 10, 17, 12, 17, 113,
		9, 17, 1, 17, 1, 17, 1, 18, 3, 18, 118, 8, 18, 1, 18, 4, 18, 121, 8, 18,
		11, 18, 12, 18, 122, 1, 18, 1, 18, 4, 18, 127, 8, 18, 11, 18, 12, 18, 128,
		3, 18, 131, 8, 18, 1, 19, 4, 19, 134, 8, 19, 11, 19, 12, 19, 135, 1, 19,
		1, 19, 0, 0, 20, 1, 1, 3, 2, 5, 3, 7, 4, 9, 5, 11, 6, 13, 7, 15, 8, 17,
		9, 19, 10, 21, 11, 23, 12, 25, 13, 27, 14, 29, 15, 31, 16, 33, 17, 35,
		18, 37, 19, 39, 20, 1, 0, 5, 2, 0, 65, 90, 97, 122, 3, 0, 48, 57, 65, 90,
		97, 122, 4, 0, 10, 10, 13, 13, 34, 34, 92, 92, 1, 0, 48, 57, 3, 0, 9, 10,
		13, 13, 32, 32, 148, 0, 1, 1, 0, 0, 0, 0, 3, 1, 0, 0, 0, 0, 5, 1, 0, 0,
		0, 0, 7, 1, 0, 0, 0, 0, 9, 1, 0, 0, 0, 0, 11, 1, 0, 0, 0, 0, 13, 1, 0,
		0, 0, 0, 15, 1, 0, 0, 0, 0, 17, 1, 0, 0, 0, 0, 19, 1, 0, 0, 0, 0, 21, 1,
		0, 0, 0, 0, 23, 1, 0, 0, 0, 0, 25, 1, 0, 0, 0, 0, 27, 1, 0, 0, 0, 0, 29,
		1, 0, 0, 0, 0, 31, 1, 0, 0, 0, 0, 33, 1, 0, 0, 0, 0, 35, 1, 0, 0, 0, 0,
		37, 1, 0, 0, 0, 0, 39, 1, 0, 0, 0, 1, 41, 1, 0, 0, 0, 3, 43, 1, 0, 0, 0,
		5, 45, 1, 0, 0, 0, 7, 47, 1, 0, 0, 0, 9, 49, 1, 0, 0, 0, 11, 51, 1, 0,
		0, 0, 13, 55, 1, 0, 0, 0, 15, 58, 1, 0, 0, 0, 17, 62, 1, 0, 0, 0, 19, 65,
		1, 0, 0, 0, 21, 69, 1, 0, 0, 0, 23, 72, 1, 0, 0, 0, 25, 75, 1, 0, 0, 0,
		27, 78, 1, 0, 0, 0, 29, 81, 1, 0, 0, 0, 31, 83, 1, 0, 0, 0, 33, 85, 1,
		0, 0, 0, 35, 105, 1, 0, 0, 0, 37, 117, 1, 0, 0, 0, 39, 133, 1, 0, 0, 0,
		41, 42, 5, 40, 0, 0, 42, 2, 1, 0, 0, 0, 43, 44, 5, 41, 0, 0, 44, 4, 1,
		0, 0, 0, 45, 46, 5, 91, 0, 0, 46, 6, 1, 0, 0, 0, 47, 48, 5, 44, 0, 0, 48,
		8, 1, 0, 0, 0, 49, 50, 5, 93, 0, 0, 50, 10, 1, 0, 0, 0, 51, 52, 5, 97,
		0, 0, 52, 53, 5, 110, 0, 0, 53, 54, 5, 100, 0, 0, 54, 12, 1, 0, 0, 0, 55,
		56, 5, 111, 0, 0, 56, 57, 5, 114, 0, 0, 57, 14, 1, 0, 0, 0, 58, 59, 5,
		110, 0, 0, 59, 60, 5, 111, 0, 0, 60, 61, 5, 116, 0, 0, 61, 16, 1, 0, 0,
		0, 62, 63, 5, 105, 0, 0, 63, 64, 5, 110, 0, 0, 64, 18, 1, 0, 0, 0, 65,
		66, 5, 111, 0, 0, 66, 67, 5, 110, 0, 0, 67, 68, 5, 101, 0, 0, 68, 20, 1,
		0, 0, 0, 69, 70, 5, 111, 0, 0, 70, 71, 5, 102, 0, 0, 71, 22, 1, 0, 0, 0,
		72, 73, 5, 62, 0, 0, 73, 74, 5, 61, 0, 0, 74, 24, 1, 0, 0, 0, 75, 76, 5,
		60, 0, 0, 76, 77, 5, 61, 0, 0, 77, 26, 1, 0, 0, 0, 78, 79, 5, 61, 0, 0,
		79, 80, 5, 61, 0, 0, 80, 28, 1, 0, 0, 0, 81, 82, 5, 62, 0, 0, 82, 30, 1,
		0, 0, 0, 83, 84, 5, 60, 0, 0, 84, 32, 1, 0, 0, 0, 85, 89, 7, 0, 0, 0, 86,
		88, 7, 1, 0, 0, 87, 86, 1, 0, 0, 0, 88, 91, 1, 0, 0, 0, 89, 87, 1, 0, 0,
		0, 89, 90, 1, 0, 0, 0, 90, 102, 1, 0, 0, 0, 91, 89, 1, 0, 0, 0, 92, 93,
		5, 46, 0, 0, 93, 97, 7, 0, 0, 0, 94, 96, 7, 1, 0, 0, 95, 94, 1, 0, 0, 0,
		96, 99, 1, 0, 0, 0, 97, 95, 1, 0, 0, 0, 97, 98, 1, 0, 0, 0, 98, 101, 1,
		0, 0, 0, 99, 97, 1, 0, 0, 0, 100, 92, 1, 0, 0, 0, 101, 104, 1, 0, 0, 0,
		102, 100, 1, 0, 0, 0, 102, 103, 1, 0, 0, 0, 103, 34, 1, 0, 0, 0, 104, 102,
		1, 0, 0, 0, 105, 111, 5, 34, 0, 0, 106, 107, 5, 92, 0, 0, 107, 110, 9,
		0, 0, 0, 108, 110, 8, 2, 0, 0, 109, 106, 1, 0, 0, 0, 109, 108, 1, 0, 0,
		0, 110, 113, 1, 0, 0, 0, 111, 109, 1, 0, 0, 0, 111, 112, 1, 0, 0, 0, 112,
		114, 1, 0, 0, 0, 113, 111, 1, 0, 0, 0, 114, 115, 5, 34, 0, 0, 115, 36,
		1, 0, 0, 0, 116, 118, 5, 45, 0, 0, 117, 116, 1, 0, 0, 0, 117, 118, 1, 0,
		0, 0, 118, 120, 1, 0, 0, 0, 119, 121, 7, 3, 0, 0, 120, 119, 1, 0, 0, 0,
		121, 122, 1, 0, 0, 0, 122, 120, 1, 0, 0, 0, 122, 123, 1, 0, 0, 0, 123,
		130, 1, 0, 0, 0, 124, 126, 5, 46, 0, 0, 125, 127, 7, 3, 0, 0, 126, 125,
		1, 0, 0, 0, 127, 128, 1, 0, 0, 0, 128, 126, 1, 0, 0, 0, 128, 129, 1, 0,
		0, 0, 129, 131, 1, 0, 0, 0, 130, 124, 1, 0, 0, 0, 130, 131, 1, 0, 0, 0,
		131, 38, 1, 0, 0, 0, 132, 134, 7, 4, 0, 0, 133, 132, 1, 0, 0, 0, 134, 135,
		1, 0, 0, 0, 135, 133, 1, 0, 0, 0, 135, 136, 1, 0, 0, 0, 136, 137, 1, 0,
		0, 0, 137, 138, 6, 19, 0, 0, 138, 40, 1, 0, 0, 0, 11, 0, 89, 97, 102, 109,
		111, 117, 122, 128, 130, 135, 1, 6, 0, 0,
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
	RuleLexerT__2     = 3
	RuleLexerT__3     = 4
	RuleLexerT__4     = 5
	RuleLexerAND      = 6
	RuleLexerOR       = 7
	RuleLexerNOT      = 8
	RuleLexerIN       = 9
	RuleLexerONE      = 10
	RuleLexerOF       = 11
	RuleLexerGTE      = 12
	RuleLexerLTE      = 13
	RuleLexerEQ       = 14
	RuleLexerGT       = 15
	RuleLexerLT       = 16
	RuleLexerVARIABLE = 17
	RuleLexerSTRING   = 18
	RuleLexerNUMBER   = 19
	RuleLexerWS       = 20
)
