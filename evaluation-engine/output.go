package evaluation_engine

import "github.com/CryptoSingh1337/beacon/evaluation-engine/internal/rules"

type Evaluation = rules.Evaluation

type RuleResult = rules.RuleResult

type Attribute = rules.Attribute

type AttributeType = rules.AttributeType

const (
	AttributeNumber     = rules.AttributeNumber
	AttributeString     = rules.AttributeString
	AttributeBoolean    = rules.AttributeBoolean
	AttributeNumberList = rules.AttributeNumberList
	AttributeStringList = rules.AttributeStringList
)

type RolloutResult = rules.RolloutResult
