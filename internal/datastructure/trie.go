package datastructure

import "sort"

// TrieNode 字典树节点。
type TrieNode struct {
	children map[rune]*TrieNode
	isEnd    bool
}

type TrieNodeState struct {
	Char     string          `json:"char"`
	Path     string          `json:"path"`
	IsEnd    bool            `json:"is_end"`
	Children []TrieNodeState `json:"children"`
}

// Trie 字典树。
type Trie struct {
	root *TrieNode
}

type TrieStep struct {
	Operation string `json:"operation"`
	Path      string `json:"path"`
}

type TrieTrace struct {
	Steps     []TrieStep `json:"steps"`
	Truncated bool       `json:"truncated"`
}

// 创建一个新节点。
func newTrieNode() *TrieNode {
	return &TrieNode{
		children: make(map[rune]*TrieNode),
	}
}

// NewTrie 创建空字典树。
func NewTrie() *Trie {
	return &Trie{
		root: newTrieNode(),
	}
}

// Insert 插入一个完整字符串。
func (t *Trie) Insert(word string) {
	if word == "" {
		return
	}

	node := t.root

	for _, ch := range word {
		if node.children[ch] == nil {
			node.children[ch] = newTrieNode()
		}

		node = node.children[ch]
	}

	node.isEnd = true
}

// findNode 查找指定路径对应的节点。
func (t *Trie) findNode(path string) *TrieNode {
	node := t.root

	for _, ch := range path {
		next := node.children[ch]

		if next == nil {
			return nil
		}

		node = next
	}

	return node
}

// Search 判断完整字符串是否存在。
func (t *Trie) Search(word string) bool {
	node := t.findNode(word)

	return node != nil && node.isEnd
}

// SearchPrefix 查询指定前缀的完整字符串。
// 原有业务查询接口，保持兼容。
func (t *Trie) SearchPrefix(
	prefix string,
	limit int,
) []string {
	return t.searchPrefix(prefix, limit, nil)
}

// 带有执行记录的可视化查询。
func (t *Trie) SearchPrefixWithTrace(
	prefix string,
	limit int,
) ([]string, TrieTrace) {

	trace := TrieTrace{
		Steps: make([]TrieStep, 0),
	}

	result := t.searchPrefix(prefix, limit, &trace)

	return result, trace
}

// 两种查询共用的核心算法。
func (t *Trie) searchPrefix(
	prefix string,
	limit int,
	trace *TrieTrace,
) []string {

	result := make([]string, 0)

	if limit <= 0 {
		return result
	}

	node := t.root
	path := ""

	trace.record("start", path)

	for _, ch := range prefix {

		path += string(ch)

		next := node.children[ch]

		if next == nil {
			trace.record("miss", path)
			return result
		}

		node = next

		trace.record("match", path)
	}

	t.collect(node, prefix, limit, &result, trace)

	return result
}

// collect 使用 DFS 收集完整字符串。
func (t *Trie) collect(
	node *TrieNode,
	path string,
	limit int,
	result *[]string,
	trace *TrieTrace,
) {
	if len(*result) >= limit {
		return
	}

	// 新增：记录访问节点。
	trace.record("visit", path)

	if node.isEnd {
		*result = append(*result, path)

		// 新增：记录收集结果。
		trace.record("collect", path)
	}

	keys := make([]rune, 0, len(node.children))

	for ch := range node.children {
		keys = append(keys, ch)
	}

	sort.Slice(keys, func(i, j int) bool {
		return keys[i] < keys[j]
	})

	for _, ch := range keys {
		if len(*result) >= limit {
			return
		}

		t.collect(
			node.children[ch],
			path+string(ch),
			limit,
			result,
			trace,
		)
	}
}

func snapshotTrieNode(
	node *TrieNode,
	char string,
	path string,
) TrieNodeState {

	state := TrieNodeState{
		Char:     char,
		Path:     path,
		IsEnd:    node.isEnd,
		Children: make([]TrieNodeState, 0),
	}

	keys := make([]rune, 0, len(node.children))

	for ch := range node.children {
		keys = append(keys, ch)
	}

	sort.Slice(keys, func(i, j int) bool {
		return keys[i] < keys[j]
	})

	for _, ch := range keys {

		child := snapshotTrieNode(
			node.children[ch],
			string(ch),
			path+string(ch),
		)

		state.Children = append(
			state.Children,
			child,
		)
	}

	return state
}

func (t *Trie) StateSnapshot() TrieNodeState {
	return snapshotTrieNode(t.root, "", "")
}

func (t *TrieTrace) record(operation, path string) {

	if t == nil {
		return
	}

	if len(t.Steps) >= 256 {
		t.Truncated = true
		return
	}

	t.Steps = append(t.Steps, TrieStep{
		Operation: operation,
		Path:      path,
	})
}
