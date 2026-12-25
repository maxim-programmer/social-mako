package trie

import "sort"

type Node struct {
	Children map[rune]*Node
	IsEnd    bool
}

type Trie struct {
	Root *Node
}

func New() *Trie {
	return &Trie{
		Root: &Node{
			Children: make(map[rune]*Node),
		},
	}
}

func (t *Trie) Insert(word string) {
	current := t.Root

	for _, char := range word {
		if current.Children[char] == nil {
			current.Children[char] = &Node{
				Children: make(map[rune]*Node),
			}
		}

		current = current.Children[char]
	}

	current.IsEnd = true
}

func (t *Trie) Search(word string) bool {
	current := t.Root

	for _, char := range word {
		next := current.Children[char]

		if next == nil {
			return false
		}

		current = next
	}

	return current.IsEnd
}

func (t *Trie) StartsWith(prefix string) bool {
	current := t.Root

	for _, char := range prefix {
		next := current.Children[char]

		if next == nil {
			return false
		}

		current = next
	}

	return true
}

func (t *Trie) Suggest(prefix string) []string {
	current := t.Root

	for _, char := range prefix {
		next := current.Children[char]

		if next == nil {
			return nil
		}

		current = next
	}

	var suggestions []string

	var collect func(node *Node, word []rune)

	collect = func(node *Node, word []rune) {
		if node.IsEnd {
			suggestions = append(suggestions, string(word))
		}

		for char, child := range node.Children {
			nextWord := append(append([]rune(nil), word...), char)
			collect(child, nextWord)
		}
	}

	collect(current, []rune(prefix))

	sort.Strings(suggestions)

	if len(suggestions) > 5 {
		suggestions = suggestions[:5]
	}

	return suggestions
}
