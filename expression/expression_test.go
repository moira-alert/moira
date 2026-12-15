package expression

import (
	"fmt"
	"testing"
	"time"

	"github.com/Knetic/govaluate"
	"github.com/patrickmn/go-cache"
	"github.com/stretchr/testify/require"

	"github.com/moira-alert/moira"
)

type getExpressionValuesTest struct {
	values        TriggerExpression
	name          string
	expectedError error
	expectedValue interface{}
}

func TestExpression(t *testing.T) {
	t.Run("Default", func(t *testing.T) {
		warnValue := 60.0
		errorValue := 90.0

		result, err := (&TriggerExpression{MainTargetValue: 10.0, WarnValue: &warnValue, ErrorValue: &errorValue, TriggerType: moira.RisingTrigger}).Evaluate()
		require.NoError(t, err)
		require.Equal(t, moira.StateOK, result)

		result, err = (&TriggerExpression{MainTargetValue: 60.0, WarnValue: &warnValue, ErrorValue: &errorValue, TriggerType: moira.RisingTrigger}).Evaluate()
		require.NoError(t, err)
		require.Equal(t, moira.StateWARN, result)

		result, err = (&TriggerExpression{MainTargetValue: 90.0, WarnValue: &warnValue, ErrorValue: &errorValue, TriggerType: moira.RisingTrigger}).Evaluate()
		require.NoError(t, err)
		require.Equal(t, moira.StateERROR, result)

		warnValue = 30.0
		errorValue = 10.0
		result, err = (&TriggerExpression{MainTargetValue: 40.0, WarnValue: &warnValue, ErrorValue: &errorValue, TriggerType: moira.FallingTrigger}).Evaluate()
		require.NoError(t, err)
		require.Equal(t, moira.StateOK, result)

		result, err = (&TriggerExpression{MainTargetValue: 20.0, WarnValue: &warnValue, ErrorValue: &errorValue, TriggerType: moira.FallingTrigger}).Evaluate()
		require.NoError(t, err)
		require.Equal(t, moira.StateWARN, result)

		result, err = (&TriggerExpression{MainTargetValue: 10.0, WarnValue: &warnValue, ErrorValue: &errorValue, TriggerType: moira.FallingTrigger}).Evaluate()
		require.NoError(t, err)
		require.Equal(t, moira.StateERROR, result)

		result, err = (&TriggerExpression{MainTargetValue: 10.0, TriggerType: moira.FallingTrigger}).Evaluate()
		require.EqualError(t, err, "error value and warning value can not be empty")
		require.Empty(t, result)

		warnValue = 30.0
		result, err = (&TriggerExpression{MainTargetValue: 40.0, WarnValue: &warnValue, TriggerType: moira.RisingTrigger}).Evaluate()
		require.NoError(t, err)
		require.Equal(t, moira.StateWARN, result)

		warnValue = 30.0
		result, err = (&TriggerExpression{MainTargetValue: 40.0, WarnValue: &warnValue, TriggerType: moira.FallingTrigger}).Evaluate()
		require.NoError(t, err)
		require.Equal(t, moira.StateOK, result)

		errorValue = 30.0
		result, err = (&TriggerExpression{MainTargetValue: 40.0, ErrorValue: &errorValue, TriggerType: moira.RisingTrigger}).Evaluate()
		require.NoError(t, err)
		require.Equal(t, moira.StateERROR, result)

		errorValue = 30.0
		result, err = (&TriggerExpression{MainTargetValue: 40.0, ErrorValue: &errorValue, TriggerType: moira.FallingTrigger}).Evaluate()
		require.NoError(t, err)
		require.Equal(t, moira.StateOK, result)
	})

	t.Run("Custom", func(t *testing.T) {
		expression := "t1 > 10 && t2 > 3 ? ERROR : OK"
		result, err := (&TriggerExpression{Expression: &expression, MainTargetValue: 11.0, AdditionalTargetsValues: map[string]float64{"t2": 4.0}, TriggerType: moira.ExpressionTrigger}).Evaluate()
		require.NoError(t, err)
		require.Equal(t, moira.StateERROR, result)

		expression = "min(t1, t2) > 10 ? ERROR : OK"
		result, err = (&TriggerExpression{Expression: &expression, MainTargetValue: 11.0, AdditionalTargetsValues: map[string]float64{"t2": 4.0}, TriggerType: moira.ExpressionTrigger}).Evaluate()
		require.EqualError(t, err, "functions is forbidden")
		require.Empty(t, result)

		expression = "PREV_STATE"
		result, err = (&TriggerExpression{Expression: &expression, MainTargetValue: 11.0, AdditionalTargetsValues: map[string]float64{"t2": 4.0}, TriggerType: moira.ExpressionTrigger, PreviousState: moira.StateNODATA}).Evaluate()
		require.NoError(t, err)
		require.Equal(t, moira.StateNODATA, result)
	})
}

func TestValidate(t *testing.T) {
	t.Run("valid_expressions", func(t *testing.T) {
		expression := "t1 > 10 && t2 > 3 ? OK : ERROR"
		err := (&TriggerExpression{Expression: &expression, MainTargetValue: 11.0, AdditionalTargetsValues: map[string]float64{"t2": 4.0}, TriggerType: moira.ExpressionTrigger}).Validate()
		require.NoError(t, err)

		expression = "t1 <= 0 ? PREV_STATE : (t1 >= 20 ? ERROR : (t1 >= 10 ? WARN : OK))"
		err = (&TriggerExpression{PreviousState: moira.StateNODATA, Expression: &expression, MainTargetValue: 11.0, AdditionalTargetsValues: map[string]float64{}, TriggerType: moira.ExpressionTrigger}).Validate()
		require.NoError(t, err)

		warnValue, errorValue := 60.0, 90.0
		err = (&TriggerExpression{PreviousState: moira.StateNODATA, Expression: nil, WarnValue: &warnValue, ErrorValue: &errorValue, TriggerType: moira.RisingTrigger, MainTargetValue: 5}).Validate()
		require.NoError(t, err, "validating simple expression")
	})

	t.Run("bad_expressions", func(t *testing.T) {
		err := (&TriggerExpression{Expression: nil, TriggerType: moira.ExpressionTrigger}).Validate()
		require.EqualError(t, err, "trigger_type set to expression, but no expression provided")
	})

	t.Run("invalid_expressions", func(t *testing.T) {
		expression := "t1 > 10 && t2 > 3 ? OK : ddd"
		err := (&TriggerExpression{Expression: &expression, MainTargetValue: 11.0, AdditionalTargetsValues: map[string]float64{"t2": 4.0}, TriggerType: moira.ExpressionTrigger}).Validate()
		require.Error(t, err)

		expression = "t1 > 10 ? OK : (t2 < 5 ? WARN : ERROR)"
		err = (&TriggerExpression{Expression: &expression, MainTargetValue: 11.0, AdditionalTargetsValues: map[string]float64{}, TriggerType: moira.ExpressionTrigger}).Validate()
		require.Error(t, err)
	})
}

func TestGetExpressionValue(t *testing.T) {
	floatVal := 10.0

	t.Run("basic_strings", func(t *testing.T) {
		getExpressionValuesTests := []getExpressionValuesTest{
			{name: "OK", expectedValue: moira.StateOK},
			{name: "WARN", expectedValue: moira.StateWARN},
			{name: "WARNING", expectedValue: moira.StateWARN},
			{name: "ERROR", expectedValue: moira.StateERROR},
			{name: "NODATA", expectedValue: moira.StateNODATA},
			{name: "ok", expectedValue: moira.StateOK},
			{name: "warn", expectedValue: moira.StateWARN},
			{name: "warning", expectedValue: moira.StateWARN},
			{name: "error", expectedValue: moira.StateERROR},
			{name: "nodata", expectedValue: moira.StateNODATA},
		}
		runGetExpressionValuesTest(t, getExpressionValuesTests)
	})

	t.Run("no_errors", func(t *testing.T) {
		getExpressionValuesTests := []getExpressionValuesTest{
			{values: TriggerExpression{WarnValue: &floatVal}, name: "WARN_VALUE", expectedValue: floatVal},
			{values: TriggerExpression{ErrorValue: &floatVal}, name: "ERROR_VALUE", expectedValue: floatVal},
			{values: TriggerExpression{MainTargetValue: 11.0}, name: "t1", expectedValue: 11.0},
			{values: TriggerExpression{MainTargetValue: 11.0}, name: "T1", expectedValue: 11.0},
			{values: TriggerExpression{AdditionalTargetsValues: map[string]float64{"t2": 1.0}}, name: "t2", expectedValue: 1.0},
			{values: TriggerExpression{AdditionalTargetsValues: map[string]float64{"t2": 1.0}}, name: "T2", expectedValue: 1.0},
			{values: TriggerExpression{AdditionalTargetsValues: map[string]float64{"t3": 4.0, "t2": 6.0}}, name: "t3", expectedValue: 4.0},
			{values: TriggerExpression{AdditionalTargetsValues: map[string]float64{"t3": 4.0, "t2": 6.0}}, name: "T3", expectedValue: 4.0},
			{values: TriggerExpression{PreviousState: moira.StateNODATA}, name: "PREV_STATE", expectedValue: moira.StateNODATA},
		}
		runGetExpressionValuesTest(t, getExpressionValuesTests)
	})

	t.Run("errors", func(t *testing.T) {
		getExpressionValuesTests := []getExpressionValuesTest{
			{name: "WARN_VALUE", expectedValue: nil, expectedError: fmt.Errorf("no value with name WARN_VALUE")},
			{name: "ERROR_VALUE", expectedValue: nil, expectedError: fmt.Errorf("no value with name ERROR_VALUE")},
			{values: TriggerExpression{AdditionalTargetsValues: map[string]float64{"t3": 4.0, "t2": 6.0}}, name: "t4", expectedValue: nil, expectedError: fmt.Errorf("no value with name t4")},
		}
		runGetExpressionValuesTest(t, getExpressionValuesTests)
	})
}

func runGetExpressionValuesTest(t *testing.T, tests []getExpressionValuesTest) {
	t.Helper()

	for _, tt := range tests {
		result, err := tt.values.Get(tt.name)
		if tt.expectedError != nil {
			require.EqualError(t, err, tt.expectedError.Error())
		}

		require.Equal(t, tt.expectedValue, result)
	}
}

func TestExprCache(t *testing.T) {
	t.Run("Expiration", func(t *testing.T) {
		exprCache.Flush()

		expression := "t1 > 10 && t2 > 3 ? ERROR : OK"

		userExpr, err := getUserExpression(expression)
		require.NoError(t, err)
		require.NotNil(t, userExpr)

		exprFromCache, ok := exprCache.Get(expression)
		require.True(t, ok, "expected expression to be in cache")
		require.Equal(t, userExpr, exprFromCache)

		evictDone := make(chan struct{})

		exprCache.OnEvicted(func(_ string, val interface{}) {
			_, ok := val.(*govaluate.EvaluableExpression)
			require.True(t, ok, "expected evicted value to be *govaluate.EvaluableExpression")
			close(evictDone)
		})

		exprCache.Delete(expression)

		select {
		case <-evictDone:
		case <-time.After(time.Second):
			t.Fatal("expected evicted callback to be called")
		}
	})

	t.Run("Flush", func(t *testing.T) {
		exprCache.Flush()

		expression := "t1 > 10 && t2 > 3 ? ERROR : OK"

		_, err := govaluate.NewEvaluableExpression(expression)
		require.NoError(t, err)

		exprCache.Add(expression, expression, cache.DefaultExpiration)

		expr, ok := exprCache.Get(expression)
		require.True(t, ok, "expected expression to be in cache")
		require.Equal(t, expression, expr)

		exprCache.Flush()

		_, ok = exprCache.Get(expression)
		require.False(t, ok, "expected expression to be removed after Flush")
	})

	t.Run("MultipleExpressions", func(t *testing.T) {
		exprCache.Flush()

		expressions := []string{
			"t1 > 10 ? ERROR : OK",
			"t1 > 20 ? WARN : OK",
			"t1 > 30 && t2 > 5 ? ERROR : OK",
			"prev_state == NODATA ? OK : ERROR",
		}

		for _, exp := range expressions {
			exprCache.Add(exp, exp, cache.DefaultExpiration)
		}

		for _, exp := range expressions {
			_, ok := exprCache.Get(exp)
			require.True(t, ok, "expected expression '%s' to be in cache", exp)
		}

		extraExpression := "t1 > 99 ? WARN : OK"

		_, ok := exprCache.Get(extraExpression)
		require.False(t, ok, "expected extra expression to not be in cache")

		exprCache.Flush()
	})
}
