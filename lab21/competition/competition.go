package competition

import (
	"container/heap"
	"fmt"
)


type Participant struct {
	ID    int
	Name  string
	Score int
}


type CompetitionSystem struct {
	participants map[int]*Participant 
	reviewQueue  *ReviewQueue          
	orderCounter int                   
}

func NewCompetitionSystem() *CompetitionSystem {
	rq := &ReviewQueue{}
	heap.Init(rq)
	return &CompetitionSystem{
		participants: make(map[int]*Participant),
		reviewQueue:  rq,
	}
}

func (cs *CompetitionSystem) AddOrUpdateParticipant(id int, name string, score int) {
	if p, exists := cs.participants[id]; exists {
		p.Name = name
		p.Score = score
		fmt.Printf("[map] Обновлён участник id=%d: %s, результат=%d\n", id, name, score)
	} else {
		cs.participants[id] = &Participant{ID: id, Name: name, Score: score}
		fmt.Printf("[map] Добавлен участник id=%d: %s, результат=%d\n", id, name, score)
	}
}

func (cs *CompetitionSystem) GetParticipant(id int) (*Participant, bool) {
	p, found := cs.participants[id]
	fmt.Printf("[map] Поиск участника id=%d: найдено=%v\n", id, found)
	return p, found
}


type ReviewTask struct {
	ParticipantID int
	Priority      int 
	order         int 
}

type ReviewQueue []*ReviewTask

func (rq ReviewQueue) Len() int { return len(rq) }
func (rq ReviewQueue) Less(i, j int) bool {
	if rq[i].Priority == rq[j].Priority {
		return rq[i].order < rq[j].order
	}
	return rq[i].Priority < rq[j].Priority
}
func (rq ReviewQueue) Swap(i, j int) { rq[i], rq[j] = rq[j], rq[i] }
func (rq *ReviewQueue) Push(x interface{}) {
	*rq = append(*rq, x.(*ReviewTask))
}
func (rq *ReviewQueue) Pop() interface{} {
	old := *rq
	n := len(old)
	task := old[n-1]
	*rq = old[:n-1]
	return task
}


func (cs *CompetitionSystem) AddToReviewQueue(participantID int, priority int) {
	task := &ReviewTask{ParticipantID: participantID, Priority: priority, order: cs.orderCounter}
	cs.orderCounter++
	heap.Push(cs.reviewQueue, task)
	fmt.Printf("[heap] В очередь проверки добавлен участник id=%d, приоритет=%d\n", participantID, priority)
}

func (cs *CompetitionSystem) ProcessNextReview() (*ReviewTask, bool) {
	if cs.reviewQueue.Len() == 0 {
		return nil, false
	}
	task := heap.Pop(cs.reviewQueue).(*ReviewTask)
	fmt.Printf("[heap] Обработана проверка: участник id=%d, приоритет=%d\n", task.ParticipantID, task.Priority)
	return task, true
}


type scoreMinHeap struct {
	items []Participant 
}

func (h *scoreMinHeap) len() int { return len(h.items) }

func (h *scoreMinHeap) siftUp(i int) {
	for i > 0 {
		parent := (i - 1) / 2
		if h.items[i].Score < h.items[parent].Score {
			h.items[i], h.items[parent] = h.items[parent], h.items[i]
			i = parent
		} else {
			break
		}
	}
}

func (h *scoreMinHeap) siftDown(i int) {
	n := len(h.items)
	for {
		left, right := 2*i+1, 2*i+2
		smallest := i
		if left < n && h.items[left].Score < h.items[smallest].Score {
			smallest = left
		}
		if right < n && h.items[right].Score < h.items[smallest].Score {
			smallest = right
		}
		if smallest == i {
			break
		}
		h.items[i], h.items[smallest] = h.items[smallest], h.items[i]
		i = smallest
	}
}

func (h *scoreMinHeap) push(p Participant) {
	h.items = append(h.items, p)
	h.siftUp(len(h.items) - 1)
}

func (h *scoreMinHeap) popMin() Participant {
	min := h.items[0]
	last := len(h.items) - 1
	h.items[0] = h.items[last]
	h.items = h.items[:last]
	if len(h.items) > 0 {
		h.siftDown(0)
	}
	return min
}


func (cs *CompetitionSystem) TopKByScore(k int) []Participant {
	h := &scoreMinHeap{}

	for _, p := range cs.participants {
		if h.len() < k {
			h.push(*p)
		} else if p.Score > h.items[0].Score {
			h.popMin()
			h.push(*p)
		}
	}


	result := make([]Participant, 0, h.len())
	for h.len() > 0 {
		result = append(result, h.popMin())
	}

	for i, j := 0, len(result)-1; i < j; i, j = i+1, j-1 {
		result[i], result[j] = result[j], result[i]
	}

	fmt.Printf("[min-heap размера K] Top-%d участников получены без полной сортировки\n", k)
	return result
}