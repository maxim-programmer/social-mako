package skiplist

import "math/rand"

const maxLevel = 12

type node struct {
	key     int
	value   int
	forward []*node
}

type Item struct {
	Key   int
	Value int
}

type SkipList struct {
	head  *node
	level int
	rng   *rand.Rand
}

func New(seed int64) *SkipList {
	return &SkipList{
		head: &node{
			forward: make([]*node, maxLevel),
		},
		level: 1,
		rng:   rand.New(rand.NewSource(seed)),
	}
}

func (sl *SkipList) randomLevel() int {
	level := 1

	for level < maxLevel && sl.rng.Intn(2) == 0 {
		level++
	}

	return level
}

func (sl *SkipList) Insert(key, value int) {
	update := make([]*node, maxLevel)
	current := sl.head

	for i := sl.level - 1; i >= 0; i-- {
		for current.forward[i] != nil &&
			current.forward[i].key < key {
			current = current.forward[i]
		}

		update[i] = current
	}

	next := update[0].forward[0]

	if next != nil && next.key == key {
		next.value = value
		return
	}

	newLevel := sl.randomLevel()

	if newLevel > sl.level {
		for i := sl.level; i < newLevel; i++ {
			update[i] = sl.head
		}

		sl.level = newLevel
	}

	newNode := &node{
		key:     key,
		value:   value,
		forward: make([]*node, newLevel),
	}

	for i := 0; i < newLevel; i++ {
		newNode.forward[i] = update[i].forward[i]
		update[i].forward[i] = newNode
	}
}

func (sl *SkipList) Search(key int) (int, bool) {
	current := sl.head

	for i := sl.level - 1; i >= 0; i-- {
		for current.forward[i] != nil &&
			current.forward[i].key < key {
			current = current.forward[i]
		}
	}

	current = current.forward[0]

	if current != nil && current.key == key {
		return current.value, true
	}

	return 0, false
}

func (sl *SkipList) Delete(key int) bool {
	update := make([]*node, maxLevel)
	current := sl.head

	for i := sl.level - 1; i >= 0; i-- {
		for current.forward[i] != nil &&
			current.forward[i].key < key {
			current = current.forward[i]
		}

		update[i] = current
	}

	target := update[0].forward[0]

	if target == nil || target.key != key {
		return false
	}

	for i := 0; i < len(target.forward); i++ {
		update[i].forward[i] = target.forward[i]
	}

	for sl.level > 1 &&
		sl.head.forward[sl.level-1] == nil {
		sl.level--
	}

	return true
}

func (sl *SkipList) Items() []Item {
	items := make([]Item, 0)

	current := sl.head.forward[0]

	for current != nil {
		items = append(items, Item{
			Key:   current.key,
			Value: current.value,
		})

		current = current.forward[0]
	}

	return items
}
