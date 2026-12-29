package reflect_test

import (
	"reflect"
	"testing"

	refl "github.com/go-jang/go/lang/reflect"
	"github.com/stretchr/testify/require"
)

func TestCycleDetectorPointer(test *testing.T) {
	detector := refl.NewCycleDetector()
	value := reflect.ValueOf(new(int))

	require.True(test, detector.Enter(value))
	require.False(test, detector.Enter(value))

	detector.Leave(value)

	require.True(test, detector.Enter(value))
	detector.Leave(value)
}

func TestCycleDetectorDistinctPointers(test *testing.T) {
	detector := refl.NewCycleDetector()
	first := reflect.ValueOf(new(int))
	second := reflect.ValueOf(new(int))

	require.True(test, detector.Enter(first))
	require.True(test, detector.Enter(second))

	detector.Leave(second)
	detector.Leave(first)
}

func TestCycleDetectorMap(test *testing.T) {
	detector := refl.NewCycleDetector()
	values := make(map[string]any)
	values["self"] = values

	value := reflect.ValueOf(values)
	nested := value.MapIndex(reflect.ValueOf("self"))

	require.True(test, detector.Enter(value))
	require.False(test, detector.Enter(nested))

	detector.Leave(value)

	require.True(test, detector.Enter(nested))
	detector.Leave(nested)
}

func TestCycleDetectorSlice(test *testing.T) {
	detector := refl.NewCycleDetector()
	values := make([]any, 1)
	values[0] = values

	value := reflect.ValueOf(values)
	nested := value.Index(0)

	require.True(test, detector.Enter(value))
	require.False(test, detector.Enter(nested))

	detector.Leave(value)

	require.True(test, detector.Enter(nested))
	detector.Leave(nested)
}

func TestCycleDetectorSliceViews(test *testing.T) {
	detector := refl.NewCycleDetector()
	values := []int{1, 2, 3}

	first := reflect.ValueOf(values)
	second := reflect.ValueOf(values[:2])

	require.True(test, detector.Enter(first))
	require.True(test, detector.Enter(second))

	detector.Leave(second)
	detector.Leave(first)
}

func TestCycleDetectorIndirectCycle(test *testing.T) {
	type Node struct {
		Next *Node
	}

	first := &Node{}
	second := &Node{Next: first}
	first.Next = second

	detector := refl.NewCycleDetector()

	firstValue := reflect.ValueOf(first)
	secondValue := firstValue.Elem().FieldByName("Next")
	nestedValue := secondValue.Elem().FieldByName("Next")

	require.True(test, detector.Enter(firstValue))
	require.True(test, detector.Enter(secondValue))
	require.False(test, detector.Enter(nestedValue))

	detector.Leave(secondValue)
	detector.Leave(firstValue)
}

func TestCycleDetectorNonReferenceValues(test *testing.T) {
	detector := refl.NewCycleDetector()

	values := []reflect.Value{
		{},
		reflect.ValueOf(100),
		reflect.ValueOf("test"),
		reflect.ValueOf(struct{}{}),
		reflect.ValueOf((*int)(nil)),
		reflect.ValueOf(map[string]any(nil)),
		reflect.ValueOf([]any(nil)),
		reflect.ValueOf([]any{}),
	}

	for _, value := range values {
		require.True(test, detector.Enter(value))
		require.True(test, detector.Enter(value))

		detector.Leave(value)
		detector.Leave(value)
	}
}
