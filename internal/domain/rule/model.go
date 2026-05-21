package rule

type MatchType string

const (
	ALL MatchType = "ALL"
	ANY MatchType = "ANY"
)

type Rule struct {
	ID              string
	ApiDefinitionID string

	Name     string
	Priority int
	Enabled  bool

	MatchType MatchType

	ResponseID string
}

type ConditionSource string

const (
	HeaderCondition       ConditionSource = "HEADER"
	QueryCondition        ConditionSource = "QUERY"
	PathCondition         ConditionSource = "PATH"
	BodyJsonPathCondition ConditionSource = "BODY_JSONPATH"
	XPathCondition        ConditionSource = "BODY_XPATH"
	CookieCondition       ConditionSource = "COOKIE"
	ClientIPCondition     ConditionSource = "CLIENT_IP"
)

type ConditionOperator string

const (
	Eq          ConditionOperator = "EQ"
	Neq         ConditionOperator = "NEQ"
	Contains    ConditionOperator = "CONTAINS"
	Regex       ConditionOperator = "REGEX"
	GreaterThan ConditionOperator = "GT"
	LessThan    ConditionOperator = "LT"
	Exists      ConditionOperator = "EXISTS"
)

type Condition struct {
	ID     string
	RuleID string

	Source   ConditionSource
	Operator ConditionOperator

	Key   string
	Value string
}
