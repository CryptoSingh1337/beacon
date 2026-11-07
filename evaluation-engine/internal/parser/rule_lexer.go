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
		"", "'('", "')'", "'['", "']'", "','", "'and'", "'or'", "'not'", "'in'",
		"'one'", "'all'", "'of'", "'segment'", "'>='", "'<='", "'=='", "'>'",
		"'<'",
	}
	staticData.SymbolicNames = []string{
		"", "LPAREN", "RPAREN", "LBRACKET", "RBRACKET", "COMMA", "AND", "OR",
		"NOT", "IN", "ONE", "ALL", "OF", "SEGMENT", "GTE", "LTE", "EQ", "GT",
		"LT", "BOOLEAN", "RESERVED_VARIABLE", "VARIABLE", "STRING", "NUMBER",
		"WS",
	}
	staticData.RuleNames = []string{
		"LPAREN", "RPAREN", "LBRACKET", "RBRACKET", "COMMA", "AND", "OR", "NOT",
		"IN", "ONE", "ALL", "OF", "SEGMENT", "GTE", "LTE", "EQ", "GT", "LT",
		"BOOLEAN", "RESERVED_VARIABLE", "VARIABLE", "PART", "RESERVED_WORD",
		"STRING", "NUMBER", "WS",
	}
	staticData.PredictionContextCache = antlr.NewPredictionContextCache()
	staticData.serializedATN = []int32{
		4, 0, 24, 196, 6, -1, 2, 0, 7, 0, 2, 1, 7, 1, 2, 2, 7, 2, 2, 3, 7, 3, 2,
		4, 7, 4, 2, 5, 7, 5, 2, 6, 7, 6, 2, 7, 7, 7, 2, 8, 7, 8, 2, 9, 7, 9, 2,
		10, 7, 10, 2, 11, 7, 11, 2, 12, 7, 12, 2, 13, 7, 13, 2, 14, 7, 14, 2, 15,
		7, 15, 2, 16, 7, 16, 2, 17, 7, 17, 2, 18, 7, 18, 2, 19, 7, 19, 2, 20, 7,
		20, 2, 21, 7, 21, 2, 22, 7, 22, 2, 23, 7, 23, 2, 24, 7, 24, 2, 25, 7, 25,
		1, 0, 1, 0, 1, 1, 1, 1, 1, 2, 1, 2, 1, 3, 1, 3, 1, 4, 1, 4, 1, 5, 1, 5,
		1, 5, 1, 5, 1, 6, 1, 6, 1, 6, 1, 7, 1, 7, 1, 7, 1, 7, 1, 8, 1, 8, 1, 8,
		1, 9, 1, 9, 1, 9, 1, 9, 1, 10, 1, 10, 1, 10, 1, 10, 1, 11, 1, 11, 1, 11,
		1, 12, 1, 12, 1, 12, 1, 12, 1, 12, 1, 12, 1, 12, 1, 12, 1, 13, 1, 13, 1,
		13, 1, 14, 1, 14, 1, 14, 1, 15, 1, 15, 1, 15, 1, 16, 1, 16, 1, 17, 1, 17,
		1, 18, 1, 18, 1, 18, 1, 18, 1, 18, 1, 18, 1, 18, 1, 18, 1, 18, 3, 18, 119,
		8, 18, 1, 19, 1, 19, 1, 19, 5, 19, 124, 8, 19, 10, 19, 12, 19, 127, 9,
		19, 1, 19, 1, 19, 1, 19, 5, 19, 132, 8, 19, 10, 19, 12, 19, 135, 9, 19,
		1, 20, 1, 20, 1, 20, 5, 20, 140, 8, 20, 10, 20, 12, 20, 143, 9, 20, 1,
		21, 1, 21, 5, 21, 147, 8, 21, 10, 21, 12, 21, 150, 9, 21, 1, 22, 1, 22,
		1, 22, 1, 22, 1, 22, 1, 22, 1, 22, 1, 22, 1, 22, 3, 22, 161, 8, 22, 1,
		23, 1, 23, 1, 23, 1, 23, 5, 23, 167, 8, 23, 10, 23, 12, 23, 170, 9, 23,
		1, 23, 1, 23, 1, 24, 3, 24, 175, 8, 24, 1, 24, 4, 24, 178, 8, 24, 11, 24,
		12, 24, 179, 1, 24, 1, 24, 4, 24, 184, 8, 24, 11, 24, 12, 24, 185, 3, 24,
		188, 8, 24, 1, 25, 4, 25, 191, 8, 25, 11, 25, 12, 25, 192, 1, 25, 1, 25,
		0, 0, 26, 1, 1, 3, 2, 5, 3, 7, 4, 9, 5, 11, 6, 13, 7, 15, 8, 17, 9, 19,
		10, 21, 11, 23, 12, 25, 13, 27, 14, 29, 15, 31, 16, 33, 17, 35, 18, 37,
		19, 39, 20, 41, 21, 43, 0, 45, 0, 47, 22, 49, 23, 51, 24, 1, 0, 5, 2, 0,
		65, 90, 97, 122, 3, 0, 48, 57, 65, 90, 97, 122, 4, 0, 10, 10, 13, 13, 34,
		34, 92, 92, 1, 0, 48, 57, 3, 0, 9, 10, 13, 13, 32, 32, 213, 0, 1, 1, 0,
		0, 0, 0, 3, 1, 0, 0, 0, 0, 5, 1, 0, 0, 0, 0, 7, 1, 0, 0, 0, 0, 9, 1, 0,
		0, 0, 0, 11, 1, 0, 0, 0, 0, 13, 1, 0, 0, 0, 0, 15, 1, 0, 0, 0, 0, 17, 1,
		0, 0, 0, 0, 19, 1, 0, 0, 0, 0, 21, 1, 0, 0, 0, 0, 23, 1, 0, 0, 0, 0, 25,
		1, 0, 0, 0, 0, 27, 1, 0, 0, 0, 0, 29, 1, 0, 0, 0, 0, 31, 1, 0, 0, 0, 0,
		33, 1, 0, 0, 0, 0, 35, 1, 0, 0, 0, 0, 37, 1, 0, 0, 0, 0, 39, 1, 0, 0, 0,
		0, 41, 1, 0, 0, 0, 0, 47, 1, 0, 0, 0, 0, 49, 1, 0, 0, 0, 0, 51, 1, 0, 0,
		0, 1, 53, 1, 0, 0, 0, 3, 55, 1, 0, 0, 0, 5, 57, 1, 0, 0, 0, 7, 59, 1, 0,
		0, 0, 9, 61, 1, 0, 0, 0, 11, 63, 1, 0, 0, 0, 13, 67, 1, 0, 0, 0, 15, 70,
		1, 0, 0, 0, 17, 74, 1, 0, 0, 0, 19, 77, 1, 0, 0, 0, 21, 81, 1, 0, 0, 0,
		23, 85, 1, 0, 0, 0, 25, 88, 1, 0, 0, 0, 27, 96, 1, 0, 0, 0, 29, 99, 1,
		0, 0, 0, 31, 102, 1, 0, 0, 0, 33, 105, 1, 0, 0, 0, 35, 107, 1, 0, 0, 0,
		37, 118, 1, 0, 0, 0, 39, 125, 1, 0, 0, 0, 41, 136, 1, 0, 0, 0, 43, 144,
		1, 0, 0, 0, 45, 160, 1, 0, 0, 0, 47, 162, 1, 0, 0, 0, 49, 174, 1, 0, 0,
		0, 51, 190, 1, 0, 0, 0, 53, 54, 5, 40, 0, 0, 54, 2, 1, 0, 0, 0, 55, 56,
		5, 41, 0, 0, 56, 4, 1, 0, 0, 0, 57, 58, 5, 91, 0, 0, 58, 6, 1, 0, 0, 0,
		59, 60, 5, 93, 0, 0, 60, 8, 1, 0, 0, 0, 61, 62, 5, 44, 0, 0, 62, 10, 1,
		0, 0, 0, 63, 64, 5, 97, 0, 0, 64, 65, 5, 110, 0, 0, 65, 66, 5, 100, 0,
		0, 66, 12, 1, 0, 0, 0, 67, 68, 5, 111, 0, 0, 68, 69, 5, 114, 0, 0, 69,
		14, 1, 0, 0, 0, 70, 71, 5, 110, 0, 0, 71, 72, 5, 111, 0, 0, 72, 73, 5,
		116, 0, 0, 73, 16, 1, 0, 0, 0, 74, 75, 5, 105, 0, 0, 75, 76, 5, 110, 0,
		0, 76, 18, 1, 0, 0, 0, 77, 78, 5, 111, 0, 0, 78, 79, 5, 110, 0, 0, 79,
		80, 5, 101, 0, 0, 80, 20, 1, 0, 0, 0, 81, 82, 5, 97, 0, 0, 82, 83, 5, 108,
		0, 0, 83, 84, 5, 108, 0, 0, 84, 22, 1, 0, 0, 0, 85, 86, 5, 111, 0, 0, 86,
		87, 5, 102, 0, 0, 87, 24, 1, 0, 0, 0, 88, 89, 5, 115, 0, 0, 89, 90, 5,
		101, 0, 0, 90, 91, 5, 103, 0, 0, 91, 92, 5, 109, 0, 0, 92, 93, 5, 101,
		0, 0, 93, 94, 5, 110, 0, 0, 94, 95, 5, 116, 0, 0, 95, 26, 1, 0, 0, 0, 96,
		97, 5, 62, 0, 0, 97, 98, 5, 61, 0, 0, 98, 28, 1, 0, 0, 0, 99, 100, 5, 60,
		0, 0, 100, 101, 5, 61, 0, 0, 101, 30, 1, 0, 0, 0, 102, 103, 5, 61, 0, 0,
		103, 104, 5, 61, 0, 0, 104, 32, 1, 0, 0, 0, 105, 106, 5, 62, 0, 0, 106,
		34, 1, 0, 0, 0, 107, 108, 5, 60, 0, 0, 108, 36, 1, 0, 0, 0, 109, 110, 5,
		116, 0, 0, 110, 111, 5, 114, 0, 0, 111, 112, 5, 117, 0, 0, 112, 119, 5,
		101, 0, 0, 113, 114, 5, 102, 0, 0, 114, 115, 5, 97, 0, 0, 115, 116, 5,
		108, 0, 0, 116, 117, 5, 115, 0, 0, 117, 119, 5, 101, 0, 0, 118, 109, 1,
		0, 0, 0, 118, 113, 1, 0, 0, 0, 119, 38, 1, 0, 0, 0, 120, 121, 3, 43, 21,
		0, 121, 122, 5, 46, 0, 0, 122, 124, 1, 0, 0, 0, 123, 120, 1, 0, 0, 0, 124,
		127, 1, 0, 0, 0, 125, 123, 1, 0, 0, 0, 125, 126, 1, 0, 0, 0, 126, 128,
		1, 0, 0, 0, 127, 125, 1, 0, 0, 0, 128, 133, 3, 45, 22, 0, 129, 130, 5,
		46, 0, 0, 130, 132, 3, 43, 21, 0, 131, 129, 1, 0, 0, 0, 132, 135, 1, 0,
		0, 0, 133, 131, 1, 0, 0, 0, 133, 134, 1, 0, 0, 0, 134, 40, 1, 0, 0, 0,
		135, 133, 1, 0, 0, 0, 136, 141, 3, 43, 21, 0, 137, 138, 5, 46, 0, 0, 138,
		140, 3, 43, 21, 0, 139, 137, 1, 0, 0, 0, 140, 143, 1, 0, 0, 0, 141, 139,
		1, 0, 0, 0, 141, 142, 1, 0, 0, 0, 142, 42, 1, 0, 0, 0, 143, 141, 1, 0,
		0, 0, 144, 148, 7, 0, 0, 0, 145, 147, 7, 1, 0, 0, 146, 145, 1, 0, 0, 0,
		147, 150, 1, 0, 0, 0, 148, 146, 1, 0, 0, 0, 148, 149, 1, 0, 0, 0, 149,
		44, 1, 0, 0, 0, 150, 148, 1, 0, 0, 0, 151, 161, 3, 11, 5, 0, 152, 161,
		3, 13, 6, 0, 153, 161, 3, 15, 7, 0, 154, 161, 3, 17, 8, 0, 155, 161, 3,
		19, 9, 0, 156, 161, 3, 21, 10, 0, 157, 161, 3, 23, 11, 0, 158, 161, 3,
		25, 12, 0, 159, 161, 3, 37, 18, 0, 160, 151, 1, 0, 0, 0, 160, 152, 1, 0,
		0, 0, 160, 153, 1, 0, 0, 0, 160, 154, 1, 0, 0, 0, 160, 155, 1, 0, 0, 0,
		160, 156, 1, 0, 0, 0, 160, 157, 1, 0, 0, 0, 160, 158, 1, 0, 0, 0, 160,
		159, 1, 0, 0, 0, 161, 46, 1, 0, 0, 0, 162, 168, 5, 34, 0, 0, 163, 164,
		5, 92, 0, 0, 164, 167, 9, 0, 0, 0, 165, 167, 8, 2, 0, 0, 166, 163, 1, 0,
		0, 0, 166, 165, 1, 0, 0, 0, 167, 170, 1, 0, 0, 0, 168, 166, 1, 0, 0, 0,
		168, 169, 1, 0, 0, 0, 169, 171, 1, 0, 0, 0, 170, 168, 1, 0, 0, 0, 171,
		172, 5, 34, 0, 0, 172, 48, 1, 0, 0, 0, 173, 175, 5, 45, 0, 0, 174, 173,
		1, 0, 0, 0, 174, 175, 1, 0, 0, 0, 175, 177, 1, 0, 0, 0, 176, 178, 7, 3,
		0, 0, 177, 176, 1, 0, 0, 0, 178, 179, 1, 0, 0, 0, 179, 177, 1, 0, 0, 0,
		179, 180, 1, 0, 0, 0, 180, 187, 1, 0, 0, 0, 181, 183, 5, 46, 0, 0, 182,
		184, 7, 3, 0, 0, 183, 182, 1, 0, 0, 0, 184, 185, 1, 0, 0, 0, 185, 183,
		1, 0, 0, 0, 185, 186, 1, 0, 0, 0, 186, 188, 1, 0, 0, 0, 187, 181, 1, 0,
		0, 0, 187, 188, 1, 0, 0, 0, 188, 50, 1, 0, 0, 0, 189, 191, 7, 4, 0, 0,
		190, 189, 1, 0, 0, 0, 191, 192, 1, 0, 0, 0, 192, 190, 1, 0, 0, 0, 192,
		193, 1, 0, 0, 0, 193, 194, 1, 0, 0, 0, 194, 195, 6, 25, 0, 0, 195, 52,
		1, 0, 0, 0, 14, 0, 118, 125, 133, 141, 148, 160, 166, 168, 174, 179, 185,
		187, 192, 1, 6, 0, 0,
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
	RuleLexerLPAREN            = 1
	RuleLexerRPAREN            = 2
	RuleLexerLBRACKET          = 3
	RuleLexerRBRACKET          = 4
	RuleLexerCOMMA             = 5
	RuleLexerAND               = 6
	RuleLexerOR                = 7
	RuleLexerNOT               = 8
	RuleLexerIN                = 9
	RuleLexerONE               = 10
	RuleLexerALL               = 11
	RuleLexerOF                = 12
	RuleLexerSEGMENT           = 13
	RuleLexerGTE               = 14
	RuleLexerLTE               = 15
	RuleLexerEQ                = 16
	RuleLexerGT                = 17
	RuleLexerLT                = 18
	RuleLexerBOOLEAN           = 19
	RuleLexerRESERVED_VARIABLE = 20
	RuleLexerVARIABLE          = 21
	RuleLexerSTRING            = 22
	RuleLexerNUMBER            = 23
	RuleLexerWS                = 24
)
