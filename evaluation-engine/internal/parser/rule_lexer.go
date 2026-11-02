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
		"'one'", "'all'", "'of'", "'>='", "'<='", "'=='", "'>'", "'<'",
	}
	staticData.SymbolicNames = []string{
		"", "", "", "", "", "", "AND", "OR", "NOT", "IN", "ONE", "ALL", "OF",
		"GTE", "LTE", "EQ", "GT", "LT", "BOOLEAN", "RESERVED_VARIABLE", "VARIABLE",
		"STRING", "NUMBER", "WS",
	}
	staticData.RuleNames = []string{
		"T__0", "T__1", "T__2", "T__3", "T__4", "AND", "OR", "NOT", "IN", "ONE",
		"ALL", "OF", "GTE", "LTE", "EQ", "GT", "LT", "BOOLEAN", "RESERVED_VARIABLE",
		"VARIABLE", "SEGMENT", "RESERVED_WORD", "STRING", "NUMBER", "WS",
	}
	staticData.PredictionContextCache = antlr.NewPredictionContextCache()
	staticData.serializedATN = []int32{
		4, 0, 23, 204, 6, -1, 2, 0, 7, 0, 2, 1, 7, 1, 2, 2, 7, 2, 2, 3, 7, 3, 2,
		4, 7, 4, 2, 5, 7, 5, 2, 6, 7, 6, 2, 7, 7, 7, 2, 8, 7, 8, 2, 9, 7, 9, 2,
		10, 7, 10, 2, 11, 7, 11, 2, 12, 7, 12, 2, 13, 7, 13, 2, 14, 7, 14, 2, 15,
		7, 15, 2, 16, 7, 16, 2, 17, 7, 17, 2, 18, 7, 18, 2, 19, 7, 19, 2, 20, 7,
		20, 2, 21, 7, 21, 2, 22, 7, 22, 2, 23, 7, 23, 2, 24, 7, 24, 1, 0, 1, 0,
		1, 1, 1, 1, 1, 2, 1, 2, 1, 3, 1, 3, 1, 4, 1, 4, 1, 5, 1, 5, 1, 5, 1, 5,
		1, 6, 1, 6, 1, 6, 1, 7, 1, 7, 1, 7, 1, 7, 1, 8, 1, 8, 1, 8, 1, 9, 1, 9,
		1, 9, 1, 9, 1, 10, 1, 10, 1, 10, 1, 10, 1, 11, 1, 11, 1, 11, 1, 12, 1,
		12, 1, 12, 1, 13, 1, 13, 1, 13, 1, 14, 1, 14, 1, 14, 1, 15, 1, 15, 1, 16,
		1, 16, 1, 17, 1, 17, 1, 17, 1, 17, 1, 17, 1, 17, 1, 17, 1, 17, 1, 17, 3,
		17, 109, 8, 17, 1, 18, 1, 18, 1, 18, 5, 18, 114, 8, 18, 10, 18, 12, 18,
		117, 9, 18, 1, 18, 1, 18, 1, 18, 5, 18, 122, 8, 18, 10, 18, 12, 18, 125,
		9, 18, 1, 19, 1, 19, 1, 19, 5, 19, 130, 8, 19, 10, 19, 12, 19, 133, 9,
		19, 1, 20, 1, 20, 5, 20, 137, 8, 20, 10, 20, 12, 20, 140, 9, 20, 1, 21,
		1, 21, 1, 21, 1, 21, 1, 21, 1, 21, 1, 21, 1, 21, 1, 21, 1, 21, 1, 21, 1,
		21, 1, 21, 1, 21, 1, 21, 1, 21, 1, 21, 1, 21, 1, 21, 1, 21, 1, 21, 1, 21,
		1, 21, 1, 21, 1, 21, 1, 21, 1, 21, 3, 21, 169, 8, 21, 1, 22, 1, 22, 1,
		22, 1, 22, 5, 22, 175, 8, 22, 10, 22, 12, 22, 178, 9, 22, 1, 22, 1, 22,
		1, 23, 3, 23, 183, 8, 23, 1, 23, 4, 23, 186, 8, 23, 11, 23, 12, 23, 187,
		1, 23, 1, 23, 4, 23, 192, 8, 23, 11, 23, 12, 23, 193, 3, 23, 196, 8, 23,
		1, 24, 4, 24, 199, 8, 24, 11, 24, 12, 24, 200, 1, 24, 1, 24, 0, 0, 25,
		1, 1, 3, 2, 5, 3, 7, 4, 9, 5, 11, 6, 13, 7, 15, 8, 17, 9, 19, 10, 21, 11,
		23, 12, 25, 13, 27, 14, 29, 15, 31, 16, 33, 17, 35, 18, 37, 19, 39, 20,
		41, 0, 43, 0, 45, 21, 47, 22, 49, 23, 1, 0, 5, 2, 0, 65, 90, 97, 122, 3,
		0, 48, 57, 65, 90, 97, 122, 4, 0, 10, 10, 13, 13, 34, 34, 92, 92, 1, 0,
		48, 57, 3, 0, 9, 10, 13, 13, 32, 32, 221, 0, 1, 1, 0, 0, 0, 0, 3, 1, 0,
		0, 0, 0, 5, 1, 0, 0, 0, 0, 7, 1, 0, 0, 0, 0, 9, 1, 0, 0, 0, 0, 11, 1, 0,
		0, 0, 0, 13, 1, 0, 0, 0, 0, 15, 1, 0, 0, 0, 0, 17, 1, 0, 0, 0, 0, 19, 1,
		0, 0, 0, 0, 21, 1, 0, 0, 0, 0, 23, 1, 0, 0, 0, 0, 25, 1, 0, 0, 0, 0, 27,
		1, 0, 0, 0, 0, 29, 1, 0, 0, 0, 0, 31, 1, 0, 0, 0, 0, 33, 1, 0, 0, 0, 0,
		35, 1, 0, 0, 0, 0, 37, 1, 0, 0, 0, 0, 39, 1, 0, 0, 0, 0, 45, 1, 0, 0, 0,
		0, 47, 1, 0, 0, 0, 0, 49, 1, 0, 0, 0, 1, 51, 1, 0, 0, 0, 3, 53, 1, 0, 0,
		0, 5, 55, 1, 0, 0, 0, 7, 57, 1, 0, 0, 0, 9, 59, 1, 0, 0, 0, 11, 61, 1,
		0, 0, 0, 13, 65, 1, 0, 0, 0, 15, 68, 1, 0, 0, 0, 17, 72, 1, 0, 0, 0, 19,
		75, 1, 0, 0, 0, 21, 79, 1, 0, 0, 0, 23, 83, 1, 0, 0, 0, 25, 86, 1, 0, 0,
		0, 27, 89, 1, 0, 0, 0, 29, 92, 1, 0, 0, 0, 31, 95, 1, 0, 0, 0, 33, 97,
		1, 0, 0, 0, 35, 108, 1, 0, 0, 0, 37, 115, 1, 0, 0, 0, 39, 126, 1, 0, 0,
		0, 41, 134, 1, 0, 0, 0, 43, 168, 1, 0, 0, 0, 45, 170, 1, 0, 0, 0, 47, 182,
		1, 0, 0, 0, 49, 198, 1, 0, 0, 0, 51, 52, 5, 40, 0, 0, 52, 2, 1, 0, 0, 0,
		53, 54, 5, 41, 0, 0, 54, 4, 1, 0, 0, 0, 55, 56, 5, 91, 0, 0, 56, 6, 1,
		0, 0, 0, 57, 58, 5, 44, 0, 0, 58, 8, 1, 0, 0, 0, 59, 60, 5, 93, 0, 0, 60,
		10, 1, 0, 0, 0, 61, 62, 5, 97, 0, 0, 62, 63, 5, 110, 0, 0, 63, 64, 5, 100,
		0, 0, 64, 12, 1, 0, 0, 0, 65, 66, 5, 111, 0, 0, 66, 67, 5, 114, 0, 0, 67,
		14, 1, 0, 0, 0, 68, 69, 5, 110, 0, 0, 69, 70, 5, 111, 0, 0, 70, 71, 5,
		116, 0, 0, 71, 16, 1, 0, 0, 0, 72, 73, 5, 105, 0, 0, 73, 74, 5, 110, 0,
		0, 74, 18, 1, 0, 0, 0, 75, 76, 5, 111, 0, 0, 76, 77, 5, 110, 0, 0, 77,
		78, 5, 101, 0, 0, 78, 20, 1, 0, 0, 0, 79, 80, 5, 97, 0, 0, 80, 81, 5, 108,
		0, 0, 81, 82, 5, 108, 0, 0, 82, 22, 1, 0, 0, 0, 83, 84, 5, 111, 0, 0, 84,
		85, 5, 102, 0, 0, 85, 24, 1, 0, 0, 0, 86, 87, 5, 62, 0, 0, 87, 88, 5, 61,
		0, 0, 88, 26, 1, 0, 0, 0, 89, 90, 5, 60, 0, 0, 90, 91, 5, 61, 0, 0, 91,
		28, 1, 0, 0, 0, 92, 93, 5, 61, 0, 0, 93, 94, 5, 61, 0, 0, 94, 30, 1, 0,
		0, 0, 95, 96, 5, 62, 0, 0, 96, 32, 1, 0, 0, 0, 97, 98, 5, 60, 0, 0, 98,
		34, 1, 0, 0, 0, 99, 100, 5, 116, 0, 0, 100, 101, 5, 114, 0, 0, 101, 102,
		5, 117, 0, 0, 102, 109, 5, 101, 0, 0, 103, 104, 5, 102, 0, 0, 104, 105,
		5, 97, 0, 0, 105, 106, 5, 108, 0, 0, 106, 107, 5, 115, 0, 0, 107, 109,
		5, 101, 0, 0, 108, 99, 1, 0, 0, 0, 108, 103, 1, 0, 0, 0, 109, 36, 1, 0,
		0, 0, 110, 111, 3, 41, 20, 0, 111, 112, 5, 46, 0, 0, 112, 114, 1, 0, 0,
		0, 113, 110, 1, 0, 0, 0, 114, 117, 1, 0, 0, 0, 115, 113, 1, 0, 0, 0, 115,
		116, 1, 0, 0, 0, 116, 118, 1, 0, 0, 0, 117, 115, 1, 0, 0, 0, 118, 123,
		3, 43, 21, 0, 119, 120, 5, 46, 0, 0, 120, 122, 3, 41, 20, 0, 121, 119,
		1, 0, 0, 0, 122, 125, 1, 0, 0, 0, 123, 121, 1, 0, 0, 0, 123, 124, 1, 0,
		0, 0, 124, 38, 1, 0, 0, 0, 125, 123, 1, 0, 0, 0, 126, 131, 3, 41, 20, 0,
		127, 128, 5, 46, 0, 0, 128, 130, 3, 41, 20, 0, 129, 127, 1, 0, 0, 0, 130,
		133, 1, 0, 0, 0, 131, 129, 1, 0, 0, 0, 131, 132, 1, 0, 0, 0, 132, 40, 1,
		0, 0, 0, 133, 131, 1, 0, 0, 0, 134, 138, 7, 0, 0, 0, 135, 137, 7, 1, 0,
		0, 136, 135, 1, 0, 0, 0, 137, 140, 1, 0, 0, 0, 138, 136, 1, 0, 0, 0, 138,
		139, 1, 0, 0, 0, 139, 42, 1, 0, 0, 0, 140, 138, 1, 0, 0, 0, 141, 142, 5,
		97, 0, 0, 142, 143, 5, 110, 0, 0, 143, 169, 5, 100, 0, 0, 144, 145, 5,
		111, 0, 0, 145, 169, 5, 114, 0, 0, 146, 147, 5, 110, 0, 0, 147, 148, 5,
		111, 0, 0, 148, 169, 5, 116, 0, 0, 149, 150, 5, 105, 0, 0, 150, 169, 5,
		110, 0, 0, 151, 152, 5, 111, 0, 0, 152, 153, 5, 110, 0, 0, 153, 169, 5,
		101, 0, 0, 154, 155, 5, 97, 0, 0, 155, 156, 5, 108, 0, 0, 156, 169, 5,
		108, 0, 0, 157, 158, 5, 111, 0, 0, 158, 169, 5, 102, 0, 0, 159, 160, 5,
		116, 0, 0, 160, 161, 5, 114, 0, 0, 161, 162, 5, 117, 0, 0, 162, 169, 5,
		101, 0, 0, 163, 164, 5, 102, 0, 0, 164, 165, 5, 97, 0, 0, 165, 166, 5,
		108, 0, 0, 166, 167, 5, 115, 0, 0, 167, 169, 5, 101, 0, 0, 168, 141, 1,
		0, 0, 0, 168, 144, 1, 0, 0, 0, 168, 146, 1, 0, 0, 0, 168, 149, 1, 0, 0,
		0, 168, 151, 1, 0, 0, 0, 168, 154, 1, 0, 0, 0, 168, 157, 1, 0, 0, 0, 168,
		159, 1, 0, 0, 0, 168, 163, 1, 0, 0, 0, 169, 44, 1, 0, 0, 0, 170, 176, 5,
		34, 0, 0, 171, 172, 5, 92, 0, 0, 172, 175, 9, 0, 0, 0, 173, 175, 8, 2,
		0, 0, 174, 171, 1, 0, 0, 0, 174, 173, 1, 0, 0, 0, 175, 178, 1, 0, 0, 0,
		176, 174, 1, 0, 0, 0, 176, 177, 1, 0, 0, 0, 177, 179, 1, 0, 0, 0, 178,
		176, 1, 0, 0, 0, 179, 180, 5, 34, 0, 0, 180, 46, 1, 0, 0, 0, 181, 183,
		5, 45, 0, 0, 182, 181, 1, 0, 0, 0, 182, 183, 1, 0, 0, 0, 183, 185, 1, 0,
		0, 0, 184, 186, 7, 3, 0, 0, 185, 184, 1, 0, 0, 0, 186, 187, 1, 0, 0, 0,
		187, 185, 1, 0, 0, 0, 187, 188, 1, 0, 0, 0, 188, 195, 1, 0, 0, 0, 189,
		191, 5, 46, 0, 0, 190, 192, 7, 3, 0, 0, 191, 190, 1, 0, 0, 0, 192, 193,
		1, 0, 0, 0, 193, 191, 1, 0, 0, 0, 193, 194, 1, 0, 0, 0, 194, 196, 1, 0,
		0, 0, 195, 189, 1, 0, 0, 0, 195, 196, 1, 0, 0, 0, 196, 48, 1, 0, 0, 0,
		197, 199, 7, 4, 0, 0, 198, 197, 1, 0, 0, 0, 199, 200, 1, 0, 0, 0, 200,
		198, 1, 0, 0, 0, 200, 201, 1, 0, 0, 0, 201, 202, 1, 0, 0, 0, 202, 203,
		6, 24, 0, 0, 203, 50, 1, 0, 0, 0, 14, 0, 108, 115, 123, 131, 138, 168,
		174, 176, 182, 187, 193, 195, 200, 1, 6, 0, 0,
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
	RuleLexerT__0              = 1
	RuleLexerT__1              = 2
	RuleLexerT__2              = 3
	RuleLexerT__3              = 4
	RuleLexerT__4              = 5
	RuleLexerAND               = 6
	RuleLexerOR                = 7
	RuleLexerNOT               = 8
	RuleLexerIN                = 9
	RuleLexerONE               = 10
	RuleLexerALL               = 11
	RuleLexerOF                = 12
	RuleLexerGTE               = 13
	RuleLexerLTE               = 14
	RuleLexerEQ                = 15
	RuleLexerGT                = 16
	RuleLexerLT                = 17
	RuleLexerBOOLEAN           = 18
	RuleLexerRESERVED_VARIABLE = 19
	RuleLexerVARIABLE          = 20
	RuleLexerSTRING            = 21
	RuleLexerNUMBER            = 22
	RuleLexerWS                = 23
)
