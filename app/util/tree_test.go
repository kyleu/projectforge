package util_test

import (
	"reflect"
	"testing"

	"projectforge.dev/projectforge/app/util"
)

const (
	testRoot       = "root"
	testChild1     = "child1"
	testGrandchild = "grandchild"
	testChild2     = "child2"
	testTag1       = "tag1"
	testTag2       = "tag2"
	testValue1     = "value1"
	testValue2     = "value2"
)

func TestNodeGet(t *testing.T) {
	t.Parallel()
	root := &util.Node[int]{
		Name: testRoot,
		Children: util.Nodes[int]{
			{Name: testChild1, Children: util.Nodes[int]{{Name: testGrandchild}}},
			{Name: testChild2},
		},
	}

	tests := []struct {
		path     []string
		expected string
	}{
		{[]string{}, testRoot},
		{[]string{testChild1}, testChild1},
		{[]string{testChild1, testGrandchild}, testGrandchild},
		{[]string{testChild2}, testChild2},
		{[]string{"nonexistent"}, ""},
	}

	for _, tt := range tests {
		result := root.Get(tt.path...)
		if result == nil && tt.expected != "" {
			t.Errorf("Expected %s, got nil for path %v", tt.expected, tt.path)
		} else if result != nil && result.Name != tt.expected {
			t.Errorf("Expected %s, got %s for path %v", tt.expected, result.Name, tt.path)
		}
	}
}

func TestNodeFlatten(t *testing.T) {
	t.Parallel()
	root := &util.Node[int]{
		Name: testRoot,
		Children: util.Nodes[int]{
			{Name: testChild1, Children: util.Nodes[int]{{Name: testGrandchild}}},
			{Name: testChild2},
		},
	}

	expected := []string{
		"root/child1/grandchild",
		"root/child1",
		"root/child2",
		testRoot,
	}

	result := root.Flatten("")
	if !reflect.DeepEqual(result, expected) {
		t.Errorf("Expected %v, got %v", expected, result)
	}
}

func TestNodesSort(t *testing.T) {
	t.Parallel()
	nodes := util.Nodes[int]{
		{Name: "c"},
		{Name: "a"},
		{Name: "b"},
	}

	sorted := nodes.Sort()
	expected := []string{"a", "b", "c"}

	for i, node := range sorted {
		if node.Name != expected[i] {
			t.Errorf("Expected %s at position %d, got %s", expected[i], i, node.Name)
		}
	}
}

func TestNodesMerge(t *testing.T) {
	t.Parallel()
	n1 := util.Nodes[int]{
		{Name: "a", Tags: []string{testTag1}},
		{Name: "b", Children: util.Nodes[int]{{Name: "b1"}}},
	}
	n2 := util.Nodes[int]{
		{Name: "a", Tags: []string{testTag2}},
		{Name: "c"},
	}

	merged := n1.Merge(n2)

	if len(merged) != 3 {
		t.Errorf("Expected 3 nodes, got %d", len(merged))
	}

	aNode := merged.Get("a")
	if aNode == nil || !reflect.DeepEqual(aNode.Tags, []string{testTag1, testTag2}) {
		t.Errorf("Incorrect merge for node 'a'")
	}

	if merged.Get("b").Children.Get("b1") == nil {
		t.Errorf("Child node 'b1' not preserved in merge")
	}

	if merged.Get("c") == nil {
		t.Errorf("Node 'c' not added in merge")
	}
}

func TestTreeFlatten(t *testing.T) {
	t.Parallel()
	tree := util.Tree[int]{
		Nodes: util.Nodes[int]{
			{Name: testRoot, Children: util.Nodes[int]{
				{Name: testChild},
			}},
		},
	}

	flattened := tree.Flatten()
	expected := []string{"root/child", testRoot}

	if !reflect.DeepEqual(flattened, expected) {
		t.Errorf("Expected %v, got %v", expected, flattened)
	}
}

func TestTreeMerge(t *testing.T) {
	t.Parallel()
	t1 := &util.Tree[int]{
		Nodes:  util.Nodes[int]{{Name: "a"}},
		Config: util.ValueMap{"key1": testValue1},
	}
	t2 := &util.Tree[int]{
		Nodes:  util.Nodes[int]{{Name: "b"}},
		Config: util.ValueMap{"key2": testValue2},
	}

	merged := t1.Merge(t2)

	if len(merged.Nodes) != 2 {
		t.Errorf("Expected 2 nodes, got %d", len(merged.Nodes))
	}

	if merged.Config["key1"] != testValue1 || merged.Config["key2"] != testValue2 {
		t.Errorf("Incorrect config merge")
	}
}
